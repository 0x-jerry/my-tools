package content

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/tts/controller"
)

type fakeManager struct {
	mu        sync.Mutex
	installed bool
}

func (m *fakeManager) Installed() bool   { m.mu.Lock(); defer m.mu.Unlock(); return m.installed }
func (m *fakeManager) TotalBytes() int64 { return 12 * 1 << 20 }
func (m *fakeManager) Install(_ context.Context, progress func(int64, int64)) error {
	progress(6*1<<20, 12*1<<20)
	m.mu.Lock()
	m.installed = true
	m.mu.Unlock()
	progress(12*1<<20, 12*1<<20)
	return nil
}
func (m *fakeManager) Delete() error { m.mu.Lock(); m.installed = false; m.mu.Unlock(); return nil }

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
	mgr := &fakeManager{}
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
		return tt.HasText("语音合成") && tt.HasText("引擎与模型") && tt.HasText("未安装") &&
			tt.HasText("下载引擎和模型") && tt.HasText("合成") && tt.HasText("要朗读的文字") &&
			tt.HasText("声音") && tt.HasText("语速") && tt.HasText("空闲")
	})
	if err := tt.Click("下载引擎和模型"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "installed", func() bool {
		return tt.HasText("已安装") && tt.HasText("删除已下载模型")
	})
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
