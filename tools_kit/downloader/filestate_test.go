package downloader

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func waitFileState(t *testing.T, m *Manager, id string, cond func(State) bool) State {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		st := m.State(id)
		if cond(st) {
			return st
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("condition not met; state=%+v", m.State(id))
	return State{}
}

func TestManagerTracksPerFileProgressAndInstalledState(t *testing.T) {
	first := []byte("first-payload")
	second := []byte("second-payload")
	release := make(chan struct{})
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/second" {
			_, _ = w.Write(second[:4])
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			<-release
			_, _ = w.Write(second[4:])
			return
		}
		_, _ = w.Write(first)
	}))
	defer srv.Close()
	res := Resource{
		ID: "pkg", Name: func(string) string { return "包" }, Dir: "pkg",
		Files: []File{
			{Name: "a.bin", Spec: Spec{URL: srv.URL + "/first", Size: int64(len(first)), SHA256: sha(first)}},
			{Name: "sub/b.bin", Spec: Spec{URL: srv.URL + "/second", Size: int64(len(second)), SHA256: sha(second)}},
		},
	}
	m := NewManager(t.TempDir(), []Resource{res})
	m.SetClient(srv.Client())
	initial := m.State("pkg")
	if initial.Status != StatusMissing || len(initial.Files) != 2 || initial.Files[0].Name != "a.bin" ||
		initial.Files[1].Name != filepath.Join("sub", "b.bin") || initial.Files[1].Hash != sha(second) ||
		initial.Files[1].Total != int64(len(second)) {
		t.Fatalf("initial = %+v", initial)
	}
	done := make(chan error, 1)
	go func() { done <- m.Install(context.Background(), "pkg", nil) }()
	mid := waitFileState(t, m, "pkg", func(st State) bool {
		return len(st.Files) == 2 && st.Files[0].Status == StatusInstalled &&
			st.Files[1].Status == StatusDownloading && st.Files[1].Downloaded > 0
	})
	if mid.Status != StatusDownloading || mid.Downloaded <= int64(len(first)) {
		t.Fatalf("mid = %+v", mid)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	final := m.State("pkg")
	if final.Status != StatusInstalled || final.Downloaded != final.Total || final.Total != int64(len(first)+len(second)) {
		t.Fatalf("final = %+v", final)
	}
	for i, f := range final.Files {
		if f.Status != StatusInstalled || f.Downloaded != f.Total || f.Err != nil {
			t.Fatalf("file %d = %+v", i, f)
		}
	}
	final.Files[0].Status = StatusFailed
	if got := m.State("pkg").Files[0].Status; got != StatusInstalled {
		t.Fatalf("snapshot shares files slice: %v", got)
	}
}

func TestManagerFileFailureAndCancelResetStates(t *testing.T) {
	good := []byte("good")
	badPayload := []byte("bad!")
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/bad":
			http.Error(w, "nope", http.StatusBadGateway)
		case "/slow":
			w.WriteHeader(http.StatusOK)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			<-r.Context().Done()
		default:
			_, _ = w.Write(good)
		}
	}))
	defer srv.Close()
	root := t.TempDir()
	res := Resource{
		ID: "pkg", Dir: "pkg",
		Files: []File{
			{Name: "a.bin", Spec: Spec{URL: srv.URL + "/good", Size: int64(len(good)), SHA256: sha(good)}},
			{Name: "b.bin", Spec: Spec{URL: srv.URL + "/bad", Size: int64(len(badPayload)), SHA256: sha(badPayload)}},
		},
	}
	m := NewManager(root, []Resource{res})
	m.SetClient(srv.Client())
	if err := m.Install(context.Background(), "pkg", nil); err == nil {
		t.Fatal("expected failure")
	}
	failed := m.State("pkg")
	if failed.Status != StatusFailed || failed.Err == nil || failed.Files[0].Status != StatusMissing ||
		failed.Files[1].Status != StatusFailed || failed.Files[1].Err == nil {
		t.Fatalf("failed = %+v", failed)
	}
	if err := m.Delete("pkg"); err != nil {
		t.Fatal(err)
	}
	if st := m.State("pkg"); st.Status != StatusMissing || st.Files[0].Status != StatusMissing || st.Files[1].Status != StatusMissing {
		t.Fatalf("after delete = %+v", st)
	}

	slow := Resource{
		ID: "slow", Dir: "slow",
		Files: []File{{Name: "s.bin", Spec: Spec{URL: srv.URL + "/slow", Size: int64(len(good)), SHA256: sha(good)}}},
	}
	ms := NewManager(root, []Resource{slow})
	ms.SetClient(srv.Client())
	done := make(chan error, 1)
	go func() { done <- ms.Install(context.Background(), "slow", nil) }()
	waitFileState(t, ms, "slow", func(st State) bool { return st.Files[0].Status == StatusDownloading })
	if !ms.Cancel("slow") {
		t.Fatal("cancel returned false")
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled install = %v", err)
	}
	canceled := ms.State("slow")
	if canceled.Status != StatusMissing || canceled.Files[0].Status != StatusMissing || canceled.Files[0].Downloaded != 0 {
		t.Fatalf("canceled = %+v", canceled)
	}
}

func TestManagerRestoresFilesAndDetectsMissingFile(t *testing.T) {
	data := []byte("payload")
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(data)
	}))
	defer srv.Close()
	root := t.TempDir()
	res := Resource{
		ID: "pkg", Dir: "pkg",
		Files: []File{
			{Name: "a.bin", Spec: Spec{URL: srv.URL + "/a", Size: int64(len(data)), SHA256: sha(data)}},
			{Name: "b.bin", Spec: Spec{URL: srv.URL + "/b", Size: int64(len(data)), SHA256: sha(data)}},
		},
	}
	m := NewManager(root, []Resource{res})
	m.SetClient(srv.Client())
	if err := m.Install(context.Background(), "pkg", nil); err != nil {
		t.Fatal(err)
	}
	m2 := NewManager(root, []Resource{res})
	restored := m2.State("pkg")
	if restored.Status != StatusInstalled || len(restored.Files) != 2 ||
		restored.Files[0].Status != StatusInstalled || restored.Files[1].Status != StatusInstalled {
		t.Fatalf("restored = %+v", restored)
	}
	if err := os.Remove(filepath.Join(root, "pkg", "b.bin")); err != nil {
		t.Fatal(err)
	}
	missing := m2.State("pkg")
	if missing.Status != StatusMissing || missing.Files[0].Status != StatusMissing || missing.Files[1].Status != StatusMissing {
		t.Fatalf("missing = %+v", missing)
	}
}
