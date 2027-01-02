package downloader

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
	"testing"
)

func sha(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func gz(t *testing.T, data []byte) []byte {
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

func TestDownloadValidatesAndExtracts(t *testing.T) {
	body := []byte("hello")
	gzBody := gz(t, body)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/plain":
			_, _ = w.Write(body)
		case "/gzip":
			_, _ = w.Write(gzBody)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	d := NewDownloader()
	d.SetClient(srv.Client())
	dir := t.TempDir()
	plain := filepath.Join(dir, "plain")
	if err := d.Download(context.Background(), Spec{URL: srv.URL + "/plain", Size: int64(len(body)), SHA256: sha(body)}, plain, nil); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(plain)
	if !bytes.Equal(got, body) {
		t.Fatalf("plain = %q", got)
	}
	out := filepath.Join(dir, "out")
	if err := d.DownloadGzip(context.Background(), Spec{URL: srv.URL + "/gzip", Size: int64(len(gzBody)), SHA256: sha(gzBody)}, out, 10, nil); err != nil {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(out)
	if !bytes.Equal(got, body) {
		t.Fatalf("gzip = %q", got)
	}
	if err := d.DownloadGzip(context.Background(), Spec{URL: srv.URL + "/gzip", Size: int64(len(gzBody)), SHA256: sha(gzBody)}, filepath.Join(dir, "big"), 2, nil); err == nil {
		t.Fatal("gzip limit accepted")
	}
	if err := d.Download(context.Background(), Spec{URL: srv.URL + "/plain", Size: int64(len(body)), SHA256: strings.Repeat("0", 64)}, filepath.Join(dir, "bad"), nil); err == nil {
		t.Fatal("bad checksum accepted")
	}
	if err := d.Download(context.Background(), Spec{URL: strings.Replace(srv.URL, "https://", "http://", 1) + "/plain", Size: int64(len(body)), SHA256: sha(body)}, filepath.Join(dir, "http"), nil); err == nil || !strings.Contains(err.Error(), "HTTPS") {
		t.Fatalf("http error = %v", err)
	}
}
