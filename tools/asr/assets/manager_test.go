package assets

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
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
	makeSpec := func(path string) Spec {
		data := files[path]
		sum := sha256.Sum256(data)
		return Spec{URL: srv.URL + path, Size: int64(len(data)), SHA256: hex.EncodeToString(sum[:])}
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

func TestManagerInstallsAndDeletesComponents(t *testing.T) {
	wasm := []byte("wasm-content")
	lid := []byte("lid-content")
	vad := []byte("vad-content")
	model := []byte("model-content-longer")
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	catalog := testCatalog(t, srv, wasm, lid, vad, model)
	defer srv.Close()

	m := NewManager(t.TempDir(), catalog)
	m.SetClient(srv.Client())
	if m.EngineInstalled() || m.ModelInstalled("zh") || m.Installed("zh") {
		t.Fatal("installed before download")
	}
	if _, err := m.EnginePaths(); err == nil {
		t.Fatal("engine paths before download")
	}
	if _, err := m.Paths("zh"); err == nil {
		t.Fatal("paths before download")
	}
	var last Progress
	if err := m.InstallEngine(context.Background(), func(p Progress) { last = p }); err != nil {
		t.Fatal(err)
	}
	if last.Downloaded != last.Total || last.Total <= 0 {
		t.Fatalf("engine progress = %+v", last)
	}
	if !m.EngineInstalled() || m.ModelInstalled("zh") || m.Installed("zh") {
		t.Fatal("engine install state wrong")
	}
	enginePaths, err := m.EnginePaths()
	if err != nil {
		t.Fatal(err)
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
	gotModel, _ := os.ReadFile(paths.Model)
	if !bytes.Equal(gotModel, model) {
		t.Fatalf("model file = %q", gotModel)
	}
	if _, err := m.Paths("en"); err == nil {
		t.Fatal("unsupported language returned paths")
	}
	if err := m.DeleteEngine(); err != nil {
		t.Fatal(err)
	}
	if m.EngineInstalled() || !m.ModelInstalled("zh") || m.Installed("zh") {
		t.Fatal("delete engine state wrong")
	}
	if err := m.InstallEngine(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if err := m.DeleteModel("zh"); err != nil {
		t.Fatal(err)
	}
	if m.ModelInstalled("zh") || m.Installed("zh") {
		t.Fatal("delete model state wrong")
	}
}

func TestManagerRejectsBadChecksumAndNonHTTPS(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	catalog := testCatalog(t, srv, []byte("wasm"), []byte("lid"), []byte("vad"), []byte("model"))
	defer srv.Close()
	catalog.Wasm.SHA256 = strings.Repeat("0", 64)
	m := NewManager(t.TempDir(), catalog)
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
