package content

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/assets"
	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
	"my-tools/tools/asr/adapter/tinyasr"
	tinyasrviews "my-tools/tools/asr/adapter/tinyasr/views"
	"my-tools/tools/asr/controller"
)

type fakeCatalog struct {
	invoked []tool.ActionRequest
	ids     []string
}

func (c *fakeCatalog) Actions() []tool.ActionInfo { return nil }
func (c *fakeCatalog) Invoke(id string, req tool.ActionRequest) error {
	c.ids = append(c.ids, id)
	c.invoked = append(c.invoked, req)
	return nil
}

type fakeHost struct {
	catalog *fakeCatalog
	opened  string
}

func (h *fakeHost) Confirm(tool.ConfirmRequest, func())    {}
func (h *fakeHost) OpenTool(string, func(tool.Controller)) {}
func (h *fakeHost) Activate()                              {}
func (h *fakeHost) CloseTray()                             {}
func (h *fakeHost) Audio() tool.AudioPlayer                { return nil }
func (h *fakeHost) OpenLink(string) bool                   { return false }
func (h *fakeHost) OpenExternal(raw string) error          { h.opened = raw; return nil }
func (h *fakeHost) ActionCatalog() tool.ActionCatalog      { return h.catalog }
func (h *fakeHost) Settings() *appsettings.Controller      { return nil }
func (h *fakeHost) OpenSettings(string)                    {}

func newPageTester(t *testing.T, ctrl *controller.Controller, host tool.Host) *ui.Tester {
	t.Helper()
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			Page(ctrl, host)()
		})
	}
	return ui.NewTester(view, 900, 1600)
}

func waitUI(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 2000 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func TestPageShowsReadyResultAndCopies(t *testing.T) {
	ctrl := controller.New(context.Background(), nil, tinyasr.New(tinyasr.NewManager(t.TempDir(), tinyasr.DefaultCatalog()), tinyasrviews.New()))
	defer ctrl.Close()
	ctrl.SetRuntimeState(controller.PhaseReady, "", "")
	ctrl.SetLastText("hello world")
	catalog := &fakeCatalog{}
	host := &fakeHost{catalog: catalog}
	tt := newPageTester(t, ctrl, host)
	waitUI(t, tt, "ready page", func() bool {
		return tt.HasText("就绪") && tt.HasText("hello world") && tt.HasText("Ctrl+Alt+Space")
	})
	if err := tt.Click("复制"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "copied", func() bool { return tt.HasText("已复制") })
	if len(catalog.ids) != 1 || catalog.ids[0] != "system/copy" || catalog.invoked[0].Selection != "hello world" {
		t.Fatalf("catalog calls = %v / %+v", catalog.ids, catalog.invoked)
	}
	if err := tt.Click("查看 TinyASR 源码"); err != nil {
		t.Fatal(err)
	}
	if host.opened != tinyasr.DefaultSpec().Attribution.SourceURL {
		t.Fatalf("opened = %q", host.opened)
	}
	ctrl.SetLastText("second")
	waitUI(t, tt, "new result", func() bool { return tt.HasText("second") && tt.HasText("复制") })

	ctrl.SetRuntimeState(controller.PhaseError, "", "model broken")
	waitUI(t, tt, "error", func() bool {
		return tt.HasText("出错了") && tt.HasText("错误：model broken")
	})
}

func TestPageNotice(t *testing.T) {
	ctrl := controller.New(context.Background(), nil, tinyasr.New(tinyasr.NewManager(t.TempDir(), tinyasr.DefaultCatalog()), tinyasrviews.New()))
	defer ctrl.Close()
	ctrl.SetRuntimeState(controller.PhaseReady, "target-changed", "")
	tt := newPageTester(t, ctrl, &fakeHost{catalog: &fakeCatalog{}})
	waitUI(t, tt, "notice", func() bool { return tt.HasText("焦点已改变，结果没有输入到新窗口。") })
}

func gzipped(t *testing.T, data []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	zw := gzip.NewWriter(&b)
	if _, err := zw.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func testAssetManager(t *testing.T, srv *httptest.Server) *tinyasr.Manager {
	t.Helper()
	files := map[string][]byte{
		"/wasm":     []byte("wasm"),
		"/lid":      gzipped(t, []byte("lid")),
		"/vad":      gzipped(t, []byte("vad")),
		"/zh-model": gzipped(t, []byte("zh-model")),
		"/en-model": gzipped(t, []byte("en-model")),
	}
	makeSpec := func(path string) assets.Spec {
		data := files[path]
		sum := sha256.Sum256(data)
		return assets.Spec{URL: srv.URL + path, Size: int64(len(data)), SHA256: hex.EncodeToString(sum[:])}
	}
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, ok := files[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(data)
	})
	cat := tinyasr.DefaultCatalog()
	cat.Wasm = makeSpec("/wasm")
	cat.TinyLID = makeSpec("/lid")
	cat.VAD = makeSpec("/vad")
	cat.Models = map[string]tinyasr.ModelSpec{
		"zh": {Language: "zh", DetectCode: "zh-Hans", File: "model.tzf", Model: makeSpec("/zh-model")},
		"en": {Language: "en", DetectCode: "en", File: "model.tzf", Model: makeSpec("/en-model")},
	}
	m := tinyasr.NewManager(t.TempDir(), cat)
	m.SetClient(srv.Client())
	return m
}

func TestPageDownloadsAndDeletesComponentsSeparately(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	defer srv.Close()
	manager := testAssetManager(t, srv)
	ctrl := controller.New(context.Background(), nil, tinyasr.New(manager, tinyasrviews.New()))
	defer ctrl.Close()
	tt := newPageTester(t, ctrl, &fakeHost{catalog: &fakeCatalog{}})
	waitUI(t, tt, "asset card", func() bool {
		return tt.HasText("引擎和模型") && tt.HasText("未安装") &&
			tt.HasText("下载引擎") && tt.HasText("下载 中文（普通话） 模型")
	})
	if !tt.HasExactText("下载") || tt.HasExactText("删除") {
		t.Fatal("download buttons should show only 下载")
	}
	for _, text := range tt.Texts() {
		if strings.Contains(text, "SHA-256") || strings.Contains(text, "model.tzf") || strings.Contains(text, "tinylid.bin") {
			t.Fatalf("asset row still shows details: %q", text)
		}
	}
	if err := tt.Click("下载引擎"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "engine installed", func() bool {
		return ctrl.EngineInstalled() && tt.HasText("删除引擎") && tt.HasText("下载 中文（普通话） 模型")
	})
	if !tt.HasExactText("删除") || !tt.HasExactText("下载") {
		t.Fatal("asset rows should show only 下载/删除 buttons")
	}
	if err := tt.Click("下载 中文（普通话） 模型"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "zh model installed", func() bool {
		return ctrl.ModelInstalled("zh") && tt.HasText("删除 中文（普通话） 模型") &&
			tt.HasText("下载 English 模型")
	})
	if err := tt.Click("删除引擎"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "engine deleted", func() bool {
		return !ctrl.EngineInstalled() && ctrl.ModelInstalled("zh") &&
			tt.HasText("下载引擎") && tt.HasText("删除 中文（普通话） 模型")
	})
	if err := tt.Click("删除 中文（普通话） 模型"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "model deleted", func() bool {
		return !ctrl.ModelInstalled("zh") && tt.HasText("下载 中文（普通话） 模型")
	})
}

func TestPageShowsEngineSelectorAtTop(t *testing.T) {
	ctrl := controller.New(context.Background(), nil, tinyasr.New(tinyasr.NewManager(t.TempDir(), tinyasr.DefaultCatalog()), tinyasrviews.New()))
	defer ctrl.Close()
	tt := newPageTester(t, ctrl, &fakeHost{catalog: &fakeCatalog{}})
	waitUI(t, tt, "engine selector", func() bool {
		return tt.HasText("识别引擎") && tt.HasText("语音识别引擎") && tt.HasExactText("TinyASR")
	})
}
