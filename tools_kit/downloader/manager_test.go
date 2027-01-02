package downloader

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

func fileFor(t *testing.T, url string, data []byte) File {
	t.Helper()
	return File{Name: "a.bin", Spec: Spec{URL: url, Size: int64(len(data)), SHA256: sha(data)}}
}

func TestManagerInstallProgressDeleteAndRestart(t *testing.T) {
	data := []byte("payload")
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(data)
	}))
	defer srv.Close()
	root := t.TempDir()
	res := Resource{ID: "one", Hash: sha(data), Dir: "one", Files: []File{fileFor(t, srv.URL+"/a", data)}}
	m := NewManager(root, []Resource{res})
	m.SetClient(srv.Client())
	if m.Installed("one") || m.State("one").Status != StatusMissing {
		t.Fatal("installed before download")
	}
	var last State
	if err := m.Install(context.Background(), "one", func(st State) { last = st }); err != nil {
		t.Fatal(err)
	}
	if !m.Installed("one") || last.Status != StatusInstalled || last.Downloaded != last.Total || last.Total != int64(len(data)) {
		t.Fatalf("state = %+v", last)
	}
	got, _ := os.ReadFile(filepath.Join(root, "one", "a.bin"))
	if string(got) != string(data) {
		t.Fatalf("file = %q", got)
	}
	m2 := NewManager(root, []Resource{res})
	if !m2.Installed("one") {
		t.Fatal("restart lost installed state")
	}
	if err := m2.Delete("one"); err != nil {
		t.Fatal(err)
	}
	if m2.Installed("one") {
		t.Fatal("still installed after delete")
	}
}

func TestManagerRejectsBadChecksumAndKeepsOldInstall(t *testing.T) {
	good := []byte("good")
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(good)
	}))
	defer srv.Close()
	root := t.TempDir()
	res := Resource{ID: "one", Dir: "one", Files: []File{fileFor(t, srv.URL+"/a", good)}}
	m := NewManager(root, []Resource{res})
	m.SetClient(srv.Client())
	if err := m.Install(context.Background(), "one", nil); err != nil {
		t.Fatal(err)
	}
	bad := res
	bad.Files = []File{fileFor(t, srv.URL+"/a", []byte("other"))}
	bad.Files[0].Spec.SHA256 = "bad"
	m2 := NewManager(root, []Resource{bad})
	m2.SetClient(srv.Client())
	if err := m2.Install(context.Background(), "one", nil); err == nil {
		t.Fatal("bad checksum accepted")
	}
	got, _ := os.ReadFile(filepath.Join(root, "one", "a.bin"))
	if string(got) != string(good) {
		t.Fatalf("old install changed: %q", got)
	}
}

func TestManagerConcurrentBusyCancelAndDelete(t *testing.T) {
	data := []byte("payload")
	started := make(chan struct{})
	release := make(chan struct{})
	var hits atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		close(started)
		<-release
		_, _ = w.Write(data)
	}))
	defer srv.Close()
	root := t.TempDir()
	m := NewManager(root, []Resource{
		{ID: "a", Dir: "a", Files: []File{fileFor(t, srv.URL+"/a", data)}},
		{ID: "b", Dir: "b", Files: []File{fileFor(t, srv.URL+"/b", data)}},
	})
	m.SetClient(srv.Client())
	done := make(chan error, 1)
	go func() { done <- m.Install(context.Background(), "a", nil) }()
	<-started
	if err := m.Install(context.Background(), "a", nil); !errors.Is(err, ErrBusy) {
		t.Fatalf("duplicate install = %v", err)
	}
	if err := m.Delete("a"); !errors.Is(err, ErrBusy) {
		t.Fatalf("delete while downloading = %v", err)
	}
	if !m.Cancel("a") {
		t.Fatal("cancel returned false")
	}
	close(release)
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled install = %v", err)
	}
	if m.Installed("a") {
		t.Fatal("canceled install marked installed")
	}
	entries, _ := os.ReadDir(root)
	if len(entries) != 0 {
		t.Fatalf("leftover staging: %v", entries)
	}
}

func TestManagerConcurrentResources(t *testing.T) {
	data := []byte("payload")
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-release
		_, _ = w.Write(data)
	}))
	defer srv.Close()
	m := NewManager(t.TempDir(), []Resource{
		{ID: "a", Dir: "a", Files: []File{fileFor(t, srv.URL+"/a", data)}},
		{ID: "b", Dir: "b", Files: []File{fileFor(t, srv.URL+"/b", data)}},
	})
	m.SetClient(srv.Client())
	errs := make(chan error, 2)
	go func() { errs <- m.Install(context.Background(), "a", nil) }()
	go func() { errs <- m.Install(context.Background(), "b", nil) }()
	for range 2 {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("downloads were serialized")
		}
	}
	close(release)
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	if !m.Installed("a") || !m.Installed("b") {
		t.Fatal("resources not installed")
	}
}

func TestManagerValidatesAndAdoptsLegacy(t *testing.T) {
	root := t.TempDir()
	bad := []Resource{{ID: "x", Dir: "../escape", Files: []File{{Name: "a", Spec: Spec{Size: 1, SHA256: "x"}}}}}
	if err := NewManager(root, bad).Install(context.Background(), "x", nil); !errors.Is(err, ErrInvalid) {
		t.Fatalf("path traversal = %v", err)
	}
	dir := filepath.Join(root, "legacy")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.bin"), []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteMarker(dir, map[string]string{"legacy": "yes"}); err != nil {
		t.Fatal(err)
	}
	res := Resource{ID: "legacy", Dir: "legacy", Files: []File{{
		Name: "a.bin", Spec: Spec{Size: 4, SHA256: sha([]byte("data"))},
	}}, Adopt: func(dir string) bool {
		var got map[string]string
		return ReadMarker(dir, &got) && got["legacy"] == "yes" && FileHasSize(filepath.Join(dir, "a.bin"), 4)
	}}
	m := NewManager(root, []Resource{res})
	if !m.Installed("legacy") {
		t.Fatal("legacy install not adopted")
	}
	if !verifyResourceMarker(dir, res) {
		t.Fatal("legacy marker not rewritten")
	}
}
