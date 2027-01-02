package content

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/tts/controller"
	"my-tools/tools_kit/downloader"
)

type fakeManager struct {
	dl *downloader.Manager
}

func newFakeManager(t *testing.T) *fakeManager {
	t.Helper()
	payload := []byte("tts")
	sum := sha256.Sum256(payload)
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(payload)
	}))
	t.Cleanup(srv.Close)
	spec := func(name string) downloader.Spec {
		return downloader.Spec{URL: srv.URL + "/" + name, Size: int64(len(payload)), SHA256: hex.EncodeToString(sum[:])}
	}
	engine := downloader.Resource{
		ID: "engine", Name: func(string) string { return "引擎" }, Hash: hex.EncodeToString(sum[:]), Dir: "engine",
		Files: []downloader.File{
			{Name: "mili.wasm", Spec: spec("mili.wasm")},
			{Name: "yomi.gguf", Spec: spec("yomi.gguf")},
			{Name: "trunk.gguf", Spec: spec("trunk.gguf")},
		},
	}
	suqing := downloader.Resource{
		ID: "voice:suqing", Name: func(string) string { return "苏晴" }, Hash: hex.EncodeToString(sum[:]), Dir: "voice-suqing",
		Files: []downloader.File{{Name: "suqing.film.gguf", Spec: spec("suqing.film.gguf")}},
	}
	linxi := downloader.Resource{
		ID: "voice:linxi", Name: func(string) string { return "林溪" }, Hash: hex.EncodeToString(sum[:]), Dir: "voice-linxi",
		Files: []downloader.File{{Name: "linxi.film.gguf", Spec: spec("linxi.film.gguf")}},
	}
	dl := downloader.NewManager(t.TempDir(), []downloader.Resource{engine, suqing, linxi})
	dl.SetClient(srv.Client())
	return &fakeManager{dl: dl}
}

func (m *fakeManager) Installed(voice string) bool {
	return m.dl.Installed("engine") && m.dl.Installed("voice:"+voice)
}
func (m *fakeManager) TotalBytes() int64 {
	total := int64(0)
	for _, st := range m.dl.States() {
		total += st.Total
	}
	return total
}
func (m *fakeManager) InstallAsset(ctx context.Context, id string, progress func(int64, int64)) error {
	return m.dl.Install(ctx, id, func(st downloader.State) {
		if progress != nil {
			progress(st.Downloaded, st.Total)
		}
	})
}
func (m *fakeManager) DeleteAsset(id string) error     { return m.dl.Delete(id) }
func (m *fakeManager) Downloader() *downloader.Manager { return m.dl }
func (m *fakeManager) CancelAsset(id string) bool      { return m.dl.Cancel(id) }
func (m *fakeManager) States() []downloader.State      { return m.dl.States() }
func (m *fakeManager) Subscribe(fn func()) func()      { return m.dl.Subscribe(fn) }

type fakeEngine struct{}

func (fakeEngine) Synthesize(context.Context, string, string, float64) ([]float32, int, error) {
	return []float32{0, 0.25, -0.25}, 24000, nil
}
func (fakeEngine) Close() error { return nil }

type fakePlayer struct {
	mu   sync.Mutex
	done func()
}

func (p *fakePlayer) Play(_ []byte, onDone func()) error {
	p.mu.Lock()
	p.done = onDone
	p.mu.Unlock()
	return nil
}
func (p *fakePlayer) Stop() {
	p.mu.Lock()
	p.done = nil
	p.mu.Unlock()
}
func (p *fakePlayer) Close() error { return nil }

func waitUI(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 3000 {
		tt.Frame()
		if cond() {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func TestPageInstallSynthesizeAndStop(t *testing.T) {
	t.Cleanup(func() { components.SelectLanguage("zh-Hans") })
	components.SelectLanguage("zh-Hans")
	mgr := newFakeManager(t)
	ctrl, err := controller.New(context.Background(), controller.Options{
		Manager: mgr,
		NewEngine: func() (controller.Engine, error) {
			return fakeEngine{}, nil
		},
		Player: &fakePlayer{},
		Voices: []controller.VoiceOption{{ID: "suqing", Name: "Suqing"}, {ID: "linxi", Name: "Linxi"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer ctrl.Close()
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			Page(ctrl, nil)()
		})
	}
	tt := ui.NewTester(view, 900, 1400)
	waitUI(t, tt, "page", func() bool {
		return tt.HasText("语音合成") && tt.HasText("引擎与模型") &&
			tt.HasText("引擎") && tt.HasText("苏晴") && tt.HasText("林溪") &&
			tt.HasExactText("下载") && tt.HasText("合成") && tt.HasText("要朗读的文字") &&
			tt.HasText("声音") && tt.HasText("语速") && tt.HasText("空闲")
	})
	if tt.HasText("mili.wasm") {
		t.Fatal("engine files shown before expanding")
	}
	if err := tt.Click("引擎"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "engine expanded", func() bool {
		return tt.HasText("mili.wasm") && tt.HasText("yomi.gguf") && tt.HasText("trunk.gguf")
	})
	if err := tt.Click("下载"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "engine installed", func() bool {
		return mgr.dl.Installed("engine") && tt.HasExactText("删除")
	})
	if err := tt.Click("下载"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "suqing installed", func() bool {
		return ctrl.Snapshot().Installed && mgr.dl.Installed("voice:suqing") && tt.HasExactText("删除")
	})
	if mgr.dl.Installed("voice:linxi") {
		t.Fatal("linxi downloaded with suqing")
	}
	if err := tt.Focus("要朗读的文字"); err != nil {
		t.Fatal(err)
	}
	tt.Type("你好")
	waitUI(t, tt, "typed", func() bool { return tt.HasText("你好") })
	if err := tt.Click("合成并播放"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "playing", func() bool { return tt.HasText("播放中") && tt.HasText("停止播放") })
	if err := tt.Click("停止播放"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "stopped", func() bool { return tt.HasText("空闲") })
}
