package overlay

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

func newViewTester(state *State) *ui.Tester {
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			components.Install(ui.Current())
			View(state)
		})
	}
	return ui.NewTester(view, overlayWideWidth, 220)
}

func waitOverlay(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 2000 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func TestViewShowsProgressResultAndErrors(t *testing.T) {
	state := NewState()
	tt := newViewTester(state)

	state.Set(ViewState{Stage: StageLoading})
	waitOverlay(t, tt, "loading", func() bool { return tt.HasText("正在加载模型…") })

	state.Set(ViewState{Stage: StageRecording})
	waitOverlay(t, tt, "recording", func() bool { return tt.HasText("正在录音…") })

	state.Set(ViewState{Stage: StageRecording, Text: "实时文字"})
	waitOverlay(t, tt, "live partial", func() bool {
		return tt.HasText("正在录音…") && tt.HasText("实时文字")
	})

	state.Set(ViewState{Stage: StageTranscribing, Text: "实时文字"})
	waitOverlay(t, tt, "transcribing partial", func() bool {
		return tt.HasText("正在识别…") && tt.HasText("实时文字")
	})

	state.Set(ViewState{Stage: StageInjecting, Text: "hello world"})
	waitOverlay(t, tt, "injecting", func() bool {
		return tt.HasText("正在输入文字…") && tt.HasText("hello world")
	})

	state.Set(ViewState{Stage: StageResult, Text: "hello world"})
	waitOverlay(t, tt, "result", func() bool {
		return tt.HasText("hello world") && !tt.HasText("正在输入文字…")
	})

	state.Set(ViewState{Stage: StageResult, Text: "kept", Message: "target-changed"})
	waitOverlay(t, tt, "target changed", func() bool {
		return tt.HasText("焦点已改变，结果没有输入到新窗口。") && tt.HasText("kept")
	})

	state.Set(ViewState{Stage: StageNoSpeech})
	waitOverlay(t, tt, "no speech", func() bool { return tt.HasText("未识别到语音") })

	state.Set(ViewState{Stage: StageError, Message: "model broken"})
	waitOverlay(t, tt, "error", func() bool {
		return tt.HasText("识别失败") && tt.HasText("错误：model broken")
	})
}
