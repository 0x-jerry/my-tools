package tinyasr

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"my-tools/tools/asr/adapter"
	"my-tools/tools_kit/downloader"
)

func gzipped(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	if _, err := zw.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func testCatalog(t *testing.T, srv *httptest.Server, wasm, lid, vad, model []byte) Catalog {
	t.Helper()
	files := map[string][]byte{
		"/wasm":  wasm,
		"/lid":   gzipped(t, lid),
		"/vad":   gzipped(t, vad),
		"/model": gzipped(t, model),
	}
	makeSpec := func(path string) downloader.Spec {
		data := files[path]
		sum := sha256.Sum256(data)
		return downloader.Spec{URL: srv.URL + path, Size: int64(len(data)), SHA256: hex.EncodeToString(sum[:])}
	}
	catalog := DefaultCatalog()
	catalog.Wasm = makeSpec("/wasm")
	catalog.TinyLID = makeSpec("/lid")
	catalog.VAD = makeSpec("/vad")
	catalog.Models = map[string]ModelSpec{
		"zh": {Language: "zh", DetectCode: "zh-Hans", File: "model.tzf", Model: makeSpec("/model")},
	}
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	})
	return catalog
}

func TestManagerInstallsComponentsAtCompatiblePaths(t *testing.T) {
	wasm := []byte("wasm-content")
	lid := []byte("lid-content")
	vad := []byte("vad-content")
	model := []byte("model-content-longer")
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	cat := testCatalog(t, srv, wasm, lid, vad, model)
	defer srv.Close()

	root := t.TempDir()
	m := NewManager(root, cat)
	m.SetClient(srv.Client())
	if m.EngineInstalled() || m.ModelInstalled("zh") || m.Installed("zh") {
		t.Fatal("installed before download")
	}
	var last adapter.Progress
	if err := m.InstallEngine(context.Background(), func(p adapter.Progress) { last = p }); err != nil {
		t.Fatal(err)
	}
	if last.Downloaded != last.Total || last.Total <= 0 {
		t.Fatalf("engine progress = %+v", last)
	}
	if !m.EngineInstalled() || m.ModelInstalled("zh") || m.Installed("zh") {
		t.Fatal("engine install state wrong")
	}
	hash := cat.Wasm.SHA256[:12]
	wantWasm := filepath.Join(root, "asr", "wasm", hash, "tinyasr.wasm")
	enginePaths, err := m.EnginePaths()
	if err != nil {
		t.Fatal(err)
	}
	if enginePaths.Wasm != wantWasm {
		t.Fatalf("wasm path = %q", enginePaths.Wasm)
	}
	gotWasm, _ := os.ReadFile(enginePaths.Wasm)
	gotLID, _ := os.ReadFile(enginePaths.LID)
	gotVAD, _ := os.ReadFile(enginePaths.VAD)
	if !bytes.Equal(gotWasm, wasm) || !bytes.Equal(gotLID, lid) || !bytes.Equal(gotVAD, vad) {
		t.Fatalf("engine files differ: %q %q %q", gotWasm, gotLID, gotVAD)
	}
	if err := m.InstallModel(context.Background(), "zh", nil); err != nil {
		t.Fatal(err)
	}
	if !m.Installed("zh") || len(m.InstalledModels()) != 1 || m.InstalledModels()[0] != "zh" {
		t.Fatal("model not installed")
	}
	paths, err := m.Paths("zh")
	if err != nil {
		t.Fatal(err)
	}
	wantModel := filepath.Join(root, "asr", "models", "zh-"+cat.Models["zh"].Model.SHA256[:12], "model.tzf")
	if paths.Model != wantModel {
		t.Fatalf("model path = %q", paths.Model)
	}
	gotModel, _ := os.ReadFile(paths.Model)
	if !bytes.Equal(gotModel, model) {
		t.Fatalf("model file = %q", gotModel)
	}
	if err := m.DeleteEngine(); err != nil {
		t.Fatal(err)
	}
	if m.EngineInstalled() || !m.ModelInstalled("zh") || m.Installed("zh") {
		t.Fatal("delete engine state wrong")
	}
	if err := m.DeleteModel("zh"); err != nil {
		t.Fatal(err)
	}
	if m.ModelInstalled("zh") {
		t.Fatal("model still installed")
	}
}

func TestManagerRejectsBadChecksumAndNonHTTPS(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	cat := testCatalog(t, srv, []byte("wasm"), []byte("lid"), []byte("vad"), []byte("model"))
	defer srv.Close()
	cat.Wasm.SHA256 = strings.Repeat("0", 64)
	m := NewManager(t.TempDir(), cat)
	m.SetClient(srv.Client())
	if err := m.InstallEngine(context.Background(), nil); err == nil {
		t.Fatal("bad checksum accepted")
	}
	if m.EngineInstalled() {
		t.Fatal("failed install reported installed")
	}
	badURL := testCatalog(t, srv, []byte("wasm"), []byte("lid"), []byte("vad"), []byte("model"))
	badURL.TinyLID.URL = strings.Replace(badURL.TinyLID.URL, "https://", "http://", 1)
	m2 := NewManager(t.TempDir(), badURL)
	m2.SetClient(srv.Client())
	if err := m2.InstallEngine(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Fatalf("non-HTTPS download error = %v", err)
	}
}

func TestManagerInstallsEngineAndModelConcurrently(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	cat := testCatalog(t, srv, []byte("wasm"), []byte("lid"), []byte("vad"), []byte("model"))
	defer srv.Close()
	files := srv.Config.Handler
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	var startCount atomic.Int32
	var serialized atomic.Bool
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/wasm" || r.URL.Path == "/model" {
			started <- struct{}{}
			if startCount.Add(1) == 2 {
				close(release)
			}
			select {
			case <-release:
			case <-time.After(2 * time.Second):
				serialized.Store(true)
				http.Error(w, "serialized", http.StatusServiceUnavailable)
				return
			}
		}
		files.ServeHTTP(w, r)
	})
	m := NewManager(t.TempDir(), cat)
	m.SetClient(srv.Client())
	errCh := make(chan error, 2)
	go func() { errCh <- m.InstallEngine(context.Background(), nil) }()
	go func() { errCh <- m.InstallModel(context.Background(), "zh", nil) }()
	for range 2 {
		if err := <-errCh; err != nil {
			t.Fatal(err)
		}
	}
	if serialized.Load() {
		t.Fatal("downloads were serialized")
	}
	if !m.EngineInstalled() || !m.ModelInstalled("zh") {
		t.Fatal("components not installed")
	}
}
