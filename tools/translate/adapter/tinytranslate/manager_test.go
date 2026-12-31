package tinytranslate

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"my-tools/tools/translate/adapter"
)

func gitBlob(data []byte) string {
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", len(data))
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))
}

func gz(data string) []byte {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	_, _ = z.Write([]byte(data))
	_ = z.Close()
	return b.Bytes()
}

func testCatalog(server string) Catalog {
	spec := func(name, body string) FileSpec {
		return FileSpec{URL: server + "/" + name, Size: int64(len(body)), GitSHA1: gitBlob([]byte(body))}
	}
	lang := func(code string) languageSpec {
		return languageSpec{
			Code: code, Name: strings.ToUpper(code),
			Lang: spec(code+".gz", string(gz(code+"lang"))),
			In:   spec(code+"_in.gz", string(gz(code+"in"))),
			Out:  spec(code+"_out.gz", string(gz(code+"out"))),
		}
	}
	return Catalog{
		Version: 3, Commit: "test",
		Wasm:      spec("tinytranslate.wasm", "wasm"),
		Core:      spec("core.gz", string(gz("core"))),
		Languages: []languageSpec{lang("en"), lang("zh")},
	}
}

func testServer(t *testing.T, cat Catalog) (*httptest.Server, *sync.Map) {
	t.Helper()
	files := map[string][]byte{}
	files["tinytranslate.wasm"] = []byte("wasm")
	for _, l := range cat.Languages {
		files[l.Code+".gz"] = gz(l.Code + "lang")
		files[l.Code+"_in.gz"] = gz(l.Code + "in")
		files[l.Code+"_out.gz"] = gz(l.Code + "out")
	}
	files["core.gz"] = gz("core")
	var seen sync.Map
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		seen.Store(name, true)
		data, ok := files[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	}))
	t.Cleanup(srv.Close)
	return srv, &seen
}

func TestInstallSharesAndDeletes(t *testing.T) {
	dir := t.TempDir()
	cat := testCatalog("https://example.invalid")
	srv, seen := testServer(t, cat)
	cat.Commit = "test"
	setURLs(&cat, srv.URL)
	m := NewManager(dir, cat)
	m.SetClient(srv.Client())
	plan, err := m.Plan("en", "zh")
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Missing) != 6 || plan.Bytes == 0 {
		t.Fatalf("missing=%d bytes=%d", len(plan.Missing), plan.Bytes)
	}
	var last adapter.Progress
	if err := m.Install(context.Background(), "en", "zh", func(p adapter.Progress) { last = p }); err != nil {
		t.Fatal(err)
	}
	if last.Total == 0 || last.Downloaded != last.Total {
		t.Fatalf("progress %+v", last)
	}
	plan, _ = m.Plan("en", "zh")
	if len(plan.Missing) != 0 {
		t.Fatalf("still missing: %+v", plan.Missing)
	}
	if _, files, err := m.Paths("en", "zh"); err != nil || len(files) != 5 {
		t.Fatalf("paths: %v, %d", err, len(files))
	}
	count := 0
	seen.Range(func(_, _ any) bool { count++; return true })
	if err := m.Install(context.Background(), "en", "zh", nil); err != nil {
		t.Fatal(err)
	}
	count2 := 0
	seen.Range(func(_, _ any) bool { count2++; return true })
	if count2 != count {
		t.Fatalf("second install downloaded again: %d -> %d", count, count2)
	}
	plan, _ = m.Plan("zh", "en")
	if len(plan.Missing) != 2 {
		t.Fatalf("reverse plan should miss input/output only: %+v", plan.Missing)
	}
	if err := m.Install(context.Background(), "zh", "en", nil); err != nil {
		t.Fatal(err)
	}
	if err := m.DeleteAll(); err != nil {
		t.Fatal(err)
	}
	plan, _ = m.Plan("en", "zh")
	if len(plan.Missing) != 6 {
		t.Fatalf("delete did not reset plan")
	}
}

func TestInstallRejectsBadChecksumAndCancellation(t *testing.T) {
	cat := testCatalog("https://example.invalid")
	srv, _ := testServer(t, cat)
	setURLs(&cat, srv.URL)
	bad := cat
	bad.Core.GitSHA1 = strings.Repeat("0", 40)
	m := NewManager(t.TempDir(), bad)
	m.SetClient(srv.Client())
	if err := m.Install(context.Background(), "en", "zh", nil); err == nil {
		t.Fatal("expected checksum failure")
	}
	if _, err := m.WasmPath(); err != nil {
		// wasm itself is valid and may have been committed before the failing core.
		t.Fatalf("wasm should not be removed: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	m = NewManager(t.TempDir(), cat)
	m.SetClient(srv.Client())
	if err := m.Install(ctx, "en", "zh", nil); err == nil {
		t.Fatal("expected cancellation")
	}
}

func TestCorruptFileShowsMissing(t *testing.T) {
	cat := testCatalog("https://example.invalid")
	srv, _ := testServer(t, cat)
	setURLs(&cat, srv.URL)
	dir := t.TempDir()
	m := NewManager(dir, cat)
	m.SetClient(srv.Client())
	if err := m.Install(context.Background(), "en", "zh", nil); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(m.root)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "core-") {
			p := filepath.Join(m.root, e.Name(), CoreFile)
			if err := os.Truncate(p, 1); err != nil {
				t.Fatal(err)
			}
		}
	}
	plan, _ := m.Plan("en", "zh")
	if len(plan.Missing) != 1 || plan.Missing[0].ID != AssetCore {
		t.Fatalf("truncated core not detected: %+v", plan.Missing)
	}
}

func reqFor(t *testing.T, m *Manager, from, to, id string) requirement {
	t.Helper()
	reqs, err := m.catalog.requirements(from, to)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range reqs {
		if r.asset.ID == id {
			return r
		}
	}
	t.Fatalf("no requirement %s", id)
	return requirement{}
}

func setURLs(cat *Catalog, base string) {
	cat.Wasm.URL = base + "/tinytranslate.wasm"
	cat.Core.URL = base + "/core.gz"
	for i := range cat.Languages {
		l := &cat.Languages[i]
		l.Lang.URL = base + "/" + l.Code + ".gz"
		l.In.URL = base + "/" + l.Code + "_in.gz"
		l.Out.URL = base + "/" + l.Code + "_out.gz"
	}
}
