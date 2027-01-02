package views

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"my-tools/internal/components"
	"my-tools/tools_kit/downloader"
)

func testHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestCardGroupExpandsDownloadsCancelsAndDeletes(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	dataA := []byte("first")
	dataB := bytes.Repeat([]byte("b"), 1<<20)
	releaseB := make(chan struct{})
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/b" {
			w.WriteHeader(http.StatusOK)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
			select {
			case <-releaseB:
			case <-r.Context().Done():
				return
			}
			_, _ = w.Write(dataB)
			return
		}
		_, _ = w.Write(dataA)
	}))
	defer srv.Close()
	mgr := downloader.NewManager(t.TempDir(), []downloader.Resource{{
		ID:   "multi",
		Name: func(string) string { return "引擎包" },
		Hash: "resourcehash1234",
		Dir:  "multi",
		Files: []downloader.File{
			{Name: "a.bin", Spec: downloader.Spec{URL: srv.URL + "/a", Size: int64(len(dataA)), SHA256: testHash(dataA)}},
			{Name: "b.bin", Spec: downloader.Spec{URL: srv.URL + "/b", Size: int64(len(dataB)), SHA256: testHash(dataB)}},
		},
	}})
	mgr.SetClient(srv.Client())
	var clicked string
	ctrl := NewController(Options{
		Manager: func() *downloader.Manager { return mgr },
		Config:  func() Config { return Config{Title: "资源下载"} },
		Download: func(id string) {
			clicked = "download:" + id
			go func() { _ = mgr.Install(context.Background(), id, nil) }()
		},
		Cancel: func(id string) {
			clicked = "cancel:" + id
			_ = mgr.Cancel(id)
		},
		Delete: func(id string) { clicked = "delete:" + id },
	})
	tt := renderCard(t, ctrl)
	waitCard(t, tt, func() bool {
		return tt.HasText("资源下载") && tt.HasText("引擎包") && tt.HasExactText("下载")
	})
	if tt.HasText("a.bin") || tt.HasText("b.bin") {
		t.Fatalf("collapsed group shows files: %v", tt.Texts())
	}
	if err := tt.Click("引擎包"); err != nil {
		t.Fatal(err)
	}
	waitCard(t, tt, func() bool {
		return tt.HasText("a.bin") && tt.HasText("b.bin") &&
			tt.HasText(testHash(dataA)[:12]) && tt.HasText(testHash(dataB)[:12]) &&
			tt.HasExactText("未下载")
	})
	if err := tt.Click("下载"); err != nil {
		t.Fatal(err)
	}
	if clicked != "download:multi" {
		t.Fatalf("download callback = %q", clicked)
	}
	waitCard(t, tt, func() bool {
		return tt.HasText("已安装") && tt.HasText("下载中") && tt.HasText("0.0 / 1.0 MB")
	})
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if clicked != "cancel:multi" {
		t.Fatalf("cancel callback = %q", clicked)
	}
	waitCard(t, tt, func() bool {
		return !tt.HasText("下载中") && !tt.HasText("已安装") && tt.HasText("未下载")
	})
	if !tt.HasText("a.bin") || !tt.HasText("b.bin") {
		t.Fatal("expansion state lost after cancel")
	}
	deadline := time.Now().Add(2 * time.Second)
	for mgr.State("multi").Status != downloader.StatusMissing && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if st := mgr.State("multi"); st.Status != downloader.StatusMissing {
		t.Fatalf("state after cancel = %+v", st)
	}
	close(releaseB)
	if err := tt.Click("下载"); err != nil {
		t.Fatal(err)
	}
	waitCard(t, tt, func() bool {
		return tt.HasText("已安装") && !tt.HasText("下载中") && tt.HasExactText("删除")
	})
	if err := tt.Click("删除"); err != nil {
		t.Fatal(err)
	}
	if clicked != "delete:multi" {
		t.Fatalf("delete callback = %q", clicked)
	}
	if err := tt.Click("引擎包"); err != nil {
		t.Fatal(err)
	}
	waitCard(t, tt, func() bool { return !tt.HasText("a.bin") && !tt.HasText("b.bin") })
}

func TestCardSingleFileDoesNotExpand(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	mgr := downloader.NewManager(t.TempDir(), []downloader.Resource{{
		ID:   "single",
		Name: func(string) string { return "单文件资源" },
		Hash: "singlehash1234",
		Dir:  "single",
		Files: []downloader.File{{
			Name: "only.bin", Spec: downloader.Spec{URL: srv.URL, Size: 1, SHA256: "00"},
		}},
	}})
	mgr.SetClient(srv.Client())
	ctrl := NewController(Options{Manager: func() *downloader.Manager { return mgr }})
	tt := renderCard(t, ctrl)
	waitCard(t, tt, func() bool {
		return tt.HasText("单文件资源") && tt.HasText("singlehash") && tt.HasExactText("下载")
	})
	if tt.HasText("only.bin") {
		t.Fatalf("single-file resource rendered child row: %v", tt.Texts())
	}
	if err := tt.Click("单文件资源"); err != nil {
		t.Fatal(err)
	}
	if tt.HasText("only.bin") {
		t.Fatalf("single-file resource expanded: %v", tt.Texts())
	}
}

func TestCardGroupDisabledAction(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	srv := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	mgr := downloader.NewManager(t.TempDir(), []downloader.Resource{{
		ID:   "multi",
		Name: func(string) string { return "禁用组" },
		Dir:  "multi",
		Files: []downloader.File{
			{Name: "a.bin", Spec: downloader.Spec{URL: srv.URL, Size: 1, SHA256: "00"}},
			{Name: "b.bin", Spec: downloader.Spec{URL: srv.URL, Size: 1, SHA256: "00"}},
		},
	}})
	mgr.SetClient(srv.Client())
	clicked := false
	ctrl := NewController(Options{
		Manager:  func() *downloader.Manager { return mgr },
		Config:   func() Config { return Config{Disabled: func(string, downloader.State) bool { return true }} },
		Download: func(string) { clicked = true },
	})
	tt := renderCard(t, ctrl)
	waitCard(t, tt, func() bool { return tt.HasText("禁用组") && tt.HasExactText("下载") })
	if err := tt.Click("下载"); err != nil {
		t.Fatal(err)
	}
	if clicked {
		t.Fatal("disabled group action fired callback")
	}
}

func TestCardShowsCancelBeforeDownloadResponseWithToolSubscription(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer srv.Close()
	mgr := downloader.NewManager(t.TempDir(), []downloader.Resource{{
		ID:   "multi",
		Name: func(string) string { return "慢速资源" },
		Dir:  "multi",
		Files: []downloader.File{
			{Name: "a.bin", Spec: downloader.Spec{URL: srv.URL + "/a", Size: 8, SHA256: testHash([]byte("12345678"))}},
			{Name: "b.bin", Spec: downloader.Spec{URL: srv.URL + "/b", Size: 8, SHA256: testHash([]byte("abcdefgh"))}},
		},
	}})
	mgr.SetClient(srv.Client())
	var clicked string
	ctrl := NewController(Options{
		Manager:   func() *downloader.Manager { return mgr },
		Subscribe: func(func()) func() { return func() {} },
		Download: func(id string) {
			clicked = "download:" + id
			go func() { _ = mgr.Install(context.Background(), id, nil) }()
		},
		Cancel: func(id string) {
			clicked = "cancel:" + id
			_ = mgr.Cancel(id)
		},
	})
	tt := renderCard(t, ctrl)
	waitCard(t, tt, func() bool { return tt.HasText("慢速资源") && tt.HasExactText("下载") })
	if err := tt.Click("下载"); err != nil {
		t.Fatal(err)
	}
	if clicked != "download:multi" {
		t.Fatalf("download callback = %q", clicked)
	}
	waitCard(t, tt, func() bool { return tt.HasExactText("取消") })
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if clicked != "cancel:multi" {
		t.Fatalf("cancel callback = %q", clicked)
	}
	waitCard(t, tt, func() bool { return tt.HasExactText("下载") && !tt.HasExactText("取消") })
}
