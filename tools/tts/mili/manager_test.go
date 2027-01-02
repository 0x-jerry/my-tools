package mili

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"my-tools/tools_kit/downloader"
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

func testFiles() map[string][]byte {
	return map[string][]byte{
		"mili.wasm":        []byte("wasm-data"),
		"yomi.gguf":        []byte("yomi-data"),
		"trunk.gguf":       []byte("trunk-data"),
		"suqing.film.gguf": []byte("suqing-film"),
		"linxi.film.gguf":  []byte("linxi-film"),
	}
}

func testServer(t *testing.T, files map[string][]byte) *httptest.Server {
	t.Helper()
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		data, ok := files[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestManagerInstallAssetsSeparately(t *testing.T) {
	files := testFiles()
	server := testServer(t, files)
	cat := testCatalog(server.URL, files)
	m := NewManager(t.TempDir(), cat)
	m.SetClient(server.Client())
	if m.EngineInstalled() || m.Installed("suqing") {
		t.Fatal("installed before download")
	}
	if _, err := m.Paths(); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("paths before install: %v", err)
	}
	engineTotal := cat.Wasm.Size + cat.Yomi.Size + cat.Trunk.Size
	var gotDone, gotTotal int64
	if err := m.InstallAsset(context.Background(), engineID, func(done, total int64) {
		gotDone, gotTotal = done, total
	}); err != nil {
		t.Fatal(err)
	}
	if !m.EngineInstalled() || m.VoiceInstalled("suqing") || m.Installed("suqing") {
		t.Fatal("engine should install without voices")
	}
	if gotDone != engineTotal || gotTotal != engineTotal {
		t.Fatalf("engine progress = %d/%d", gotDone, gotTotal)
	}
	if _, err := m.Paths(); !errors.Is(err, ErrIncomplete) {
		t.Fatalf("paths without voices: %v", err)
	}
	suqing, _ := cat.Voice("suqing")
	if err := m.InstallAsset(context.Background(), voiceAssetID("suqing"), func(done, total int64) {
		gotDone, gotTotal = done, total
	}); err != nil {
		t.Fatal(err)
	}
	if gotDone != suqing.Film.Size || gotTotal != suqing.Film.Size {
		t.Fatalf("voice progress = %d/%d", gotDone, gotTotal)
	}
	if !m.Installed("suqing") || m.Installed("linxi") || m.VoiceInstalled("linxi") {
		t.Fatal("only suqing should be installed")
	}
	paths, err := m.Paths()
	if err != nil {
		t.Fatal(err)
	}
	if paths.Adapters["suqing"] == "" || paths.Adapters["linxi"] != "" {
		t.Fatalf("adapters = %v", paths.Adapters)
	}
	if err := m.InstallAsset(context.Background(), voiceAssetID("linxi"), nil); err != nil {
		t.Fatal(err)
	}
	if paths, err = m.Paths(); err != nil || paths.Adapters["linxi"] == "" {
		t.Fatalf("linxi paths: %v %v", paths.Adapters, err)
	}
	if err := m.DeleteAsset(voiceAssetID("suqing")); err != nil {
		t.Fatal(err)
	}
	if !m.EngineInstalled() || m.VoiceInstalled("suqing") || !m.Installed("linxi") {
		t.Fatal("delete voice should keep engine and other voices")
	}
	if err := m.DeleteAsset(engineID); err != nil {
		t.Fatal(err)
	}
	if m.EngineInstalled() || m.Installed("linxi") || !m.VoiceInstalled("linxi") {
		t.Fatal("delete engine should keep voice files")
	}
}

func TestManagerChecksumFailureAndCancel(t *testing.T) {
	files := testFiles()
	served := testFiles()
	served["yomi.gguf"] = []byte("bad-data")
	server := testServer(t, served)
	cat := testCatalog(server.URL, files)
	m := NewManager(t.TempDir(), cat)
	m.SetClient(server.Client())
	if err := m.InstallAsset(context.Background(), engineID, nil); err == nil {
		t.Fatal("checksum mismatch accepted")
	}
	if m.EngineInstalled() {
		t.Fatal("partial install marked installed")
	}

	m2 := NewManager(t.TempDir(), testCatalog(server.URL, testFiles()))
	m2.SetClient(server.Client())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := m2.InstallAsset(ctx, engineID, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}

func TestManagerBusyAndParallelAssets(t *testing.T) {
	files := testFiles()
	release := make(chan struct{})
	started := make(chan struct{})
	var once sync.Once
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if name == "yomi.gguf" {
			once.Do(func() { close(started) })
			<-release
		}
		_, _ = w.Write(files[name])
	}))
	defer server.Close()
	m := NewManager(t.TempDir(), testCatalog(server.URL, files))
	m.SetClient(server.Client())
	done := make(chan error, 1)
	go func() { done <- m.InstallAsset(context.Background(), engineID, nil) }()
	<-started
	if err := m.InstallAsset(context.Background(), engineID, nil); !errors.Is(err, ErrBusy) {
		t.Fatalf("busy install: %v", err)
	}
	if err := m.InstallAsset(context.Background(), voiceAssetID("suqing"), nil); err != nil {
		t.Fatalf("parallel voice install: %v", err)
	}
	if !m.VoiceInstalled("suqing") || m.EngineInstalled() {
		t.Fatal("voice should finish while engine is downloading")
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestManagerAdoptsLegacyInstall(t *testing.T) {
	files := testFiles()
	cat := testCatalog("https://example.invalid", files)
	root := t.TempDir()
	dir := filepath.Join(root, "tts", "engine-"+downloader.ShortHash(cat.Wasm.SHA256))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old := legacyMarker{WasmSHA: cat.Wasm.SHA256, YomiSHA: cat.Yomi.SHA256, TrunkSHA: cat.Trunk.SHA256, Films: map[string]string{}}
	for _, v := range cat.Voices {
		old.Films[v.ID] = v.Film.SHA256
	}
	if err := downloader.WriteMarker(dir, old); err != nil {
		t.Fatal(err)
	}
	m := NewManager(root, cat)
	if !m.EngineInstalled() || !m.Installed("suqing") || !m.Installed("linxi") {
		t.Fatal("legacy install not adopted")
	}
	paths, err := m.Paths()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"suqing", "linxi"} {
		if paths.Adapters[id] == "" {
			t.Fatalf("missing adapter path %s", id)
		}
		if _, err := os.Stat(paths.Adapters[id]); err != nil {
			t.Fatalf("adapter file %s: %v", id, err)
		}
		if _, err := os.Stat(filepath.Join(dir, id+".film.gguf")); !os.IsNotExist(err) {
			t.Fatalf("legacy film %s still in engine dir", id)
		}
	}
}

func TestManagerAdoptsLegacyEngineOnly(t *testing.T) {
	files := testFiles()
	cat := testCatalog("https://example.invalid", files)
	root := t.TempDir()
	dir := filepath.Join(root, "tts", "engine-"+downloader.ShortHash(cat.Wasm.SHA256))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"mili.wasm", "yomi.gguf", "trunk.gguf"} {
		if err := os.WriteFile(filepath.Join(dir, name), files[name], 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old := legacyMarker{WasmSHA: cat.Wasm.SHA256, YomiSHA: cat.Yomi.SHA256, TrunkSHA: cat.Trunk.SHA256}
	if err := downloader.WriteMarker(dir, old); err != nil {
		t.Fatal(err)
	}
	m := NewManager(root, cat)
	if !m.EngineInstalled() || m.VoiceInstalled("suqing") {
		t.Fatal("legacy engine-only state not preserved")
	}
}
