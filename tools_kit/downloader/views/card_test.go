package views

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools_kit/downloader"
)

func renderCard(t *testing.T, ctrl *Controller) *ui.Tester {
	t.Helper()
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			Card(ctrl)
		})
	}
	return ui.NewTester(view, 900, 800)
}

func waitCard(t *testing.T, tt *ui.Tester, cond func() bool) {
	t.Helper()
	for range 1000 {
		tt.Frame()
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timeout; texts=%v", tt.Texts())
}

func waitState(t *testing.T, mgr *downloader.Manager, id string, status downloader.Status) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if mgr.State(id).Status == status {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("state for %s = %v, want %v", id, mgr.State(id).Status, status)
}

func TestCardRendersManagerStatesAndActions(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	payload := []byte("resource")
	sum := sha256.Sum256(payload)
	hash := hex.EncodeToString(sum[:])
	blocked := make(chan struct{})
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/blocked" {
			w.WriteHeader(http.StatusOK)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			close(blocked)
			<-r.Context().Done()
			return
		}
		if r.URL.Path == "/bad" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_, _ = w.Write(payload)
	}))
	defer srv.Close()
	mgr := downloader.NewManager(t.TempDir(), []downloader.Resource{
		{ID: "missing", Name: func(string) string { return "语言模型" }, Hash: "abcdef0123456789", Dir: "missing", Files: []downloader.File{{Name: "m.bin", Spec: downloader.Spec{URL: srv.URL + "/missing", Size: int64(len(payload)), SHA256: hash}}}},
		{ID: "busy", Name: func(string) string { return "引擎" }, Hash: "1234567890abcdef", Dir: "busy", Files: []downloader.File{{Name: "b.bin", Spec: downloader.Spec{URL: srv.URL + "/blocked", Size: 2 << 20, SHA256: hash}}}},
		{ID: "ready", Name: func(string) string { return "语音" }, Hash: "fedcba0987654321", Dir: "ready", Files: []downloader.File{{Name: "r.bin", Spec: downloader.Spec{URL: srv.URL + "/ready", Size: int64(len(payload)), SHA256: hash}}}},
		{ID: "bad", Name: func(string) string { return "模型" }, Hash: "1111222233334444", Dir: "bad", Files: []downloader.File{{Name: "f.bin", Spec: downloader.Spec{URL: srv.URL + "/bad", Size: int64(len(payload)), SHA256: hash}}}},
	})
	mgr.SetClient(srv.Client())
	if err := mgr.Install(context.Background(), "ready", nil); err != nil {
		t.Fatal(err)
	}
	if err := mgr.Install(context.Background(), "bad", nil); err == nil {
		t.Fatal("expected bad install failure")
	}
	go func() { _ = mgr.Install(context.Background(), "busy", nil) }()
	select {
	case <-blocked:
	case <-time.After(3 * time.Second):
		t.Fatal("blocked request did not start")
	}
	waitState(t, mgr, "busy", downloader.StatusDownloading)
	var clicked string
	ctrl := NewController(Options{
		Manager: func() *downloader.Manager { return mgr },
		Config: func() Config {
			return Config{
				Title:       "资源下载",
				Description: "管理资源",
			}
		},
		Download: func(id string) { clicked = "download:" + id },
		Cancel: func(id string) {
			clicked = "cancel:" + id
			_ = mgr.Cancel(id)
		},
		Delete: func(id string) { clicked = "delete:" + id },
	})
	tt := renderCard(t, ctrl)
	waitCard(t, tt, func() bool {
		return tt.HasText("资源下载") && tt.HasText("语言模型") && tt.HasText("abcdef012345") &&
			tt.HasExactText("下载") && tt.HasExactText("取消") && tt.HasExactText("删除") && tt.HasText("0.0 / 2.0 MB")
	})
	if err := tt.Click("下载"); err != nil {
		t.Fatal(err)
	}
	if clicked != "download:missing" {
		t.Fatalf("download callback = %q", clicked)
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if clicked != "cancel:busy" {
		t.Fatalf("cancel callback = %q", clicked)
	}
	if err := tt.Click("删除"); err != nil {
		t.Fatal(err)
	}
	if clicked != "delete:ready" {
		t.Fatalf("delete callback = %q", clicked)
	}
	waitState(t, mgr, "busy", downloader.StatusMissing)
}

func TestCardDisablesActions(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	mgr := downloader.NewManager(t.TempDir(), []downloader.Resource{
		{ID: "x", Name: func(string) string { return "模型" }, Hash: "abcd", Dir: "x", Files: []downloader.File{{Name: "x.bin", Spec: downloader.Spec{URL: srv.URL, Size: 1, SHA256: "00"}}}},
	})
	mgr.SetClient(srv.Client())
	clicked := false
	ctrl := NewController(Options{
		Manager: func() *downloader.Manager { return mgr },
		Config: func() Config {
			return Config{
				Disabled: func(id string, st downloader.State) bool { return true },
			}
		},
		Download: func(string) { clicked = true },
	})
	tt := renderCard(t, ctrl)
	waitCard(t, tt, func() bool { return tt.HasText("模型") })
	if err := tt.Click("下载"); err != nil {
		t.Fatal(err)
	}
	if clicked {
		t.Fatal("disabled action fired callback")
	}
}
