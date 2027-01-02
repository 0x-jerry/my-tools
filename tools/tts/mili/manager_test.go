package mili

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func testCatalog(serverURL string, files map[string][]byte) Catalog {
	spec := func(name string) FileSpec {
		data := files[name]
		sum := sha256.Sum256(data)
		return FileSpec{URL: serverURL + "/" + name, Size: int64(len(data)), SHA256: hex.EncodeToString(sum[:])}
	}
	return Catalog{
		Wasm:  spec("mili.wasm"),
		Yomi:  spec("yomi.gguf"),
		Trunk: spec("trunk.gguf"),
		Voices: []VoiceSpec{
			{ID: "suqing", Name: "Suqing", Film: spec("suqing.film.gguf")},
			{ID: "linxi", Name: "Linxi", Film: spec("linxi.film.gguf")},
		},
	}
}

func TestManagerInstallPathsDelete(t *testing.T) {
	files := map[string][]byte{
		"mili.wasm":        []byte("wasm-data"),
		"yomi.gguf":        []byte("yomi-data"),
		"trunk.gguf":       []byte("trunk-data"),
		"suqing.film.gguf": []byte("suqing-film"),
		"linxi.film.gguf":  []byte("linxi-film"),
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		data, ok := files[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	}))
	defer server.Close()
	cat := testCatalog(server.URL, files)
	m := NewManager(t.TempDir(), cat)
	m.SetClient(server.Client())
	if m.Installed() {
		t.Fatal("installed before download")
	}
	if _, err := m.Paths(); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("paths before install: %v", err)
	}
	var mu sync.Mutex
	var lastDone, lastTotal int64
	if err := m.Install(context.Background(), func(done, total int64) {
		mu.Lock()
		lastDone, lastTotal = done, total
		mu.Unlock()
	}); err != nil {
		t.Fatal(err)
	}
	if !m.Installed() {
		t.Fatal("not installed")
	}
	if lastDone != cat.TotalBytes() || lastTotal != cat.TotalBytes() {
		t.Fatalf("progress = %d/%d", lastDone, lastTotal)
	}
	paths, err := m.Paths()
	if err != nil {
		t.Fatal(err)
	}
	for name, path := range map[string]string{"wasm": paths.Wasm, "yomi": paths.Yomi, "trunk": paths.Trunk} {
		if path == "" {
			t.Fatalf("missing path %s", name)
		}
	}
	for _, id := range []string{"suqing", "linxi"} {
		if paths.Adapters[id] == "" {
			t.Fatalf("missing adapter path %s", id)
		}
	}
	if err := m.Delete(); err != nil {
		t.Fatal(err)
	}
	if m.Installed() {
		t.Fatal("still installed after delete")
	}
}

func TestManagerChecksumFailureAndCancel(t *testing.T) {
	files := map[string][]byte{
		"mili.wasm":        []byte("wasm-data"),
		"yomi.gguf":        []byte("yomi-data"),
		"trunk.gguf":       []byte("trunk-data"),
		"suqing.film.gguf": []byte("suqing-film"),
		"linxi.film.gguf":  []byte("linxi-film"),
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		data := files[name]
		if name == "yomi.gguf" {
			data = []byte("bad-data")
		}
		_, _ = w.Write(data)
	}))
	defer server.Close()
	cat := testCatalog(server.URL, files)
	m := NewManager(t.TempDir(), cat)
	m.SetClient(server.Client())
	if err := m.Install(context.Background(), nil); err == nil {
		t.Fatal("checksum mismatch accepted")
	}
	if m.Installed() {
		t.Fatal("partial install marked installed")
	}

	// A second manager with a canceled context should not install.
	m2 := NewManager(t.TempDir(), testCatalog(server.URL, files))
	m2.SetClient(server.Client())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := m2.Install(ctx, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}

func TestManagerBusy(t *testing.T) {
	files := map[string][]byte{
		"mili.wasm":        bytes.Repeat([]byte("a"), 1024),
		"yomi.gguf":        bytes.Repeat([]byte("b"), 1024),
		"trunk.gguf":       bytes.Repeat([]byte("c"), 1024),
		"suqing.film.gguf": bytes.Repeat([]byte("d"), 1024),
		"linxi.film.gguf":  bytes.Repeat([]byte("e"), 1024),
	}
	release := make(chan struct{})
	started := make(chan struct{})
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-started:
		default:
			close(started)
		}
		<-release
		name := strings.TrimPrefix(r.URL.Path, "/")
		_, _ = w.Write(files[name])
	}))
	defer server.Close()
	m := NewManager(t.TempDir(), testCatalog(server.URL, files))
	m.SetClient(server.Client())
	done := make(chan error, 1)
	go func() { done <- m.Install(context.Background(), nil) }()
	<-started
	if err := m.Install(context.Background(), nil); !errors.Is(err, ErrBusy) {
		t.Fatalf("busy install: %v", err)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
