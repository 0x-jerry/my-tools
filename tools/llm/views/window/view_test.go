package window

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/tools/llm/controller"
	"my-tools/tools/llm/locales"
)

func TestViewFillsFloatingWindowWidth(t *testing.T) {
	p := &fakePlatform{area: Rect{Width: 1200, Height: 800}}
	rt, ctrl := newTestRuntime(t, &fakeHost{}, p)
	if _, err := ctrl.OpenAgent("explain", ""); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func() {
		components.Install(ui.Current())
		View(rt)
	}, WindowWidth, WindowHeight)
	for range 200 {
		tt.Frame()
	}
	m := locales.In("zh-Hans")
	composer, ok := tt.Find(m.LlmChatComposerLabel())
	if !ok || composer.W < WindowWidth*0.6 {
		t.Fatalf("composer width = %v, ok=%v", composer.W, ok)
	}
	send, ok := tt.Find(m.LlmChatSend())
	if !ok || send.X < WindowWidth/2 {
		t.Fatalf("send rect = %+v, ok=%v", send, ok)
	}
	if _, ok := tt.Find(m.LlmModelSelectPlaceholder()); !ok {
		t.Fatal("model selector missing from composer")
	}
	if !tt.HasText("OpenAI/gpt-4o-mini") {
		t.Fatalf("provider/model selector label missing: %v", tt.Texts())
	}
}

func configureTestProvider(t *testing.T, ctrl *controller.Controller) {
	t.Helper()
	ctrl.EditProviderDraft(1)
	ctrl.SetProviderDraft(controller.ProviderDraft{ID: 1, Name: "OpenAI", BaseURL: "https://api.openai.com/v1", APIKey: "k", Model: "gpt-4o-mini"})
	if err := ctrl.SaveProviderDraft(); err != nil {
		t.Fatal(err)
	}
	ctrl.CancelProviderDraft()
}

func mountView(t *testing.T, rt *Runtime) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() {
		components.Install(ui.Current())
		View(rt)
	}, WindowWidth, WindowHeight)
	return tt
}

func frameUntil(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for range 500 {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestComposerEnterAndAltEnterSendModes(t *testing.T) {
	m := locales.In("zh-Hans")
	t.Run("enter sends", func(t *testing.T) {
		p := &fakePlatform{area: Rect{Width: 1200, Height: 800}}
		rt, ctrl := newTestRuntime(t, &fakeHost{}, p)
		configureTestProvider(t, ctrl)
		if _, err := ctrl.OpenAgent("explain", ""); err != nil {
			t.Fatal(err)
		}
		tt := mountView(t, rt)
		frameUntil(t, tt, "composer", func() bool {
			_, ok := tt.Find(m.LlmChatComposerLabel())
			return ok
		})
		if err := tt.Click(m.LlmChatComposerLabel()); err != nil {
			t.Fatal(err)
		}
		tt.Type("hello")
		tt.Key(0, ui.KeyEnter)
		frameUntil(t, tt, "message sent", func() bool {
			snap := ctrl.Snapshot()
			return len(snap.Messages) == 2 && snap.Composer == ""
		})
		if got := ctrl.Snapshot().Messages[0].Content; got != "hello" {
			t.Fatalf("sent = %q", got)
		}
	})
	t.Run("alt+enter sends and enter breaks line", func(t *testing.T) {
		p := &fakePlatform{area: Rect{Width: 1200, Height: 800}}
		rt, ctrl, settingsCtrl := newTestRuntimeWithSettings(t, &fakeHost{}, p, fakeStreamer{})
		configureTestProvider(t, ctrl)
		if err := settingsCtrl.SetToolSettings(controller.ToolID, []byte(`{"sendMode":"alt+enter"}`), controller.SettingsModel{}.Normalize); err != nil {
			t.Fatal(err)
		}
		if _, err := ctrl.OpenAgent("explain", ""); err != nil {
			t.Fatal(err)
		}
		tt := mountView(t, rt)
		frameUntil(t, tt, "composer", func() bool {
			_, ok := tt.Find(m.LlmChatComposerLabel())
			return ok
		})
		if err := tt.Click(m.LlmChatComposerLabel()); err != nil {
			t.Fatal(err)
		}
		tt.Type("hello")
		tt.Key(0, ui.KeyEnter)
		for range 5 {
			tt.Frame()
		}
		if len(ctrl.Snapshot().Messages) != 0 || ctrl.Snapshot().Composer != "hello\n" {
			t.Fatalf("after enter: messages=%d composer=%q", len(ctrl.Snapshot().Messages), ctrl.Snapshot().Composer)
		}
		tt.Key(ui.Alt, ui.KeyEnter)
		frameUntil(t, tt, "alt+enter sent", func() bool {
			snap := ctrl.Snapshot()
			return len(snap.Messages) == 2 && snap.Composer == ""
		})
		if got := ctrl.Snapshot().Messages[0].Content; got != "hello" {
			t.Fatalf("sent = %q", got)
		}
	})
}

func TestChatScrollsToBottomTracksStreamingAndPausesOnManualScroll(t *testing.T) {
	m := locales.In("zh-Hans")
	p := &fakePlatform{area: Rect{Width: 1200, Height: 800}}
	rt, ctrl := newTestRuntime(t, &fakeHost{}, p)
	configureTestProvider(t, ctrl)
	if _, err := ctrl.OpenAgent("explain", ""); err != nil {
		t.Fatal(err)
	}
	send := func(text string) {
		t.Helper()
		before := len(ctrl.Snapshot().Messages)
		if err := ctrl.Send(text); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			snap := ctrl.Snapshot()
			if !snap.Streaming && len(snap.Messages) == before+2 {
				return
			}
			time.Sleep(2 * time.Millisecond)
		}
		t.Fatalf("send %q did not finish", text)
	}
	for i := range 16 {
		send(fmt.Sprintf("history-message-%02d", i))
	}
	tt := mountView(t, rt)
	frameUntil(t, tt, "history", func() bool {
		_, ok := tt.Find("history-message-15")
		return ok
	})
	composer, _ := tt.Find(m.LlmChatComposerLabel())
	last, _ := tt.Find("history-message-15")
	if last.Y+last.H > composer.Y {
		t.Fatalf("initial view not at bottom: last=%+v composer=%+v", last, composer)
	}
	if _, ok := tt.Find(m.LlmChatScrollBottom()); ok {
		t.Fatal("scroll-to-bottom button shown while following bottom")
	}

	send("history-message-16")
	frameUntil(t, tt, "auto-scrolled new message", func() bool {
		r, ok := tt.Find("history-message-16")
		c, _ := tt.Find(m.LlmChatComposerLabel())
		return ok && r.Y+r.H <= c.Y
	})

	tt.Scroll(ui.Point{X: 220, Y: 240}, 0, -160)
	frameUntil(t, tt, "scroll button after manual scroll", func() bool {
		_, ok := tt.Find(m.LlmChatScrollBottom())
		return ok
	})

	if err := tt.Click(m.LlmChatScrollBottom()); err != nil {
		t.Fatal(err)
	}
	frameUntil(t, tt, "clicked scroll to bottom", func() bool {
		if _, ok := tt.Find(m.LlmChatScrollBottom()); ok {
			return false
		}
		r, ok := tt.Find("history-message-15")
		c, _ := tt.Find(m.LlmChatComposerLabel())
		return ok && r.Y+r.H <= c.Y
	})

	tt.Scroll(ui.Point{X: 220, Y: 240}, 0, -160)
	frameUntil(t, tt, "scroll button after second manual scroll", func() bool {
		_, ok := tt.Find(m.LlmChatScrollBottom())
		return ok
	})

	send("history-message-17")
	frameUntil(t, tt, "send scrolls to bottom", func() bool {
		if _, ok := tt.Find(m.LlmChatScrollBottom()); ok {
			return false
		}
		r, ok := tt.Find("history-message-17")
		c, _ := tt.Find(m.LlmChatComposerLabel())
		return ok && r.Y+r.H <= c.Y
	})
}

func TestStreamingRevealContinuesAfterDone(t *testing.T) {
	p := &fakePlatform{area: Rect{Width: 1200, Height: 800}}
	streamer := newScriptedStreamer()
	rt, ctrl, _ := newTestRuntimeWithSettings(t, &fakeHost{}, p, streamer)
	configureTestProvider(t, ctrl)
	if _, err := ctrl.OpenAgent("explain", ""); err != nil {
		t.Fatal(err)
	}
	tt := mountView(t, rt)
	m := locales.In("zh-Hans")
	frameUntil(t, tt, "composer", func() bool {
		_, ok := tt.Find(m.LlmChatComposerLabel())
		return ok
	})
	if err := ctrl.Send("question"); err != nil {
		t.Fatal(err)
	}
	streamer.push(t, strings.Repeat("word ", 80)+"finalword")
	frameUntil(t, tt, "streaming text", func() bool {
		return tt.HasText("word")
	})
	if tt.HasText("finalword") {
		t.Fatal("stream text shown all at once")
	}
	streamer.finish()
	frameUntil(t, tt, "stream done", func() bool {
		return !ctrl.Snapshot().Streaming
	})
	if tt.HasText("finalword") {
		t.Fatal("stream completion jumped to the full text")
	}
	frameUntil(t, tt, "text revealed", func() bool {
		return tt.HasText("finalword")
	})
}

func TestReasoningAutoCollapsesWhenAnswerStarts(t *testing.T) {
	p := &fakePlatform{area: Rect{Width: 1200, Height: 800}}
	streamer := newScriptedStreamer()
	rt, ctrl, _ := newTestRuntimeWithSettings(t, &fakeHost{}, p, streamer)
	configureTestProvider(t, ctrl)
	if _, err := ctrl.OpenAgent("explain", ""); err != nil {
		t.Fatal(err)
	}
	tt := mountView(t, rt)
	m := locales.In("zh-Hans")
	frameUntil(t, tt, "composer", func() bool {
		_, ok := tt.Find(m.LlmChatComposerLabel())
		return ok
	})
	if err := ctrl.Send("question"); err != nil {
		t.Fatal(err)
	}
	streamer.pushReasoning(t, "step one")
	frameUntil(t, tt, "reasoning expanded", func() bool {
		return tt.HasText("step one")
	})
	streamer.push(t, "answer")
	frameUntil(t, tt, "reasoning collapsed", func() bool {
		return tt.HasText("answer") && !tt.HasText("step one")
	})
	streamer.finish()
	frameUntil(t, tt, "stream done", func() bool {
		return !ctrl.Snapshot().Streaming
	})
	if tt.HasText("step one") {
		t.Fatal("reasoning reopened after stream ended")
	}
}

func TestReasoningManualToggleOverridesAutoState(t *testing.T) {
	p := &fakePlatform{area: Rect{Width: 1200, Height: 800}}
	streamer := newScriptedStreamer()
	rt, ctrl, _ := newTestRuntimeWithSettings(t, &fakeHost{}, p, streamer)
	configureTestProvider(t, ctrl)
	if _, err := ctrl.OpenAgent("explain", ""); err != nil {
		t.Fatal(err)
	}
	tt := mountView(t, rt)
	m := locales.In("zh-Hans")
	frameUntil(t, tt, "composer", func() bool {
		_, ok := tt.Find(m.LlmChatComposerLabel())
		return ok
	})
	if err := ctrl.Send("question"); err != nil {
		t.Fatal(err)
	}
	streamer.pushReasoning(t, "step one")
	frameUntil(t, tt, "reasoning expanded", func() bool {
		return tt.HasText("step one")
	})
	if err := tt.Click(m.LlmChatThought()); err != nil {
		t.Fatal(err)
	}
	frameUntil(t, tt, "reasoning collapsed manually", func() bool {
		return !tt.HasText("step one")
	})
	streamer.pushReasoning(t, "\nstep two")
	frameUntil(t, tt, "second reasoning chunk", func() bool {
		msgs := ctrl.Snapshot().Messages
		return len(msgs) == 2 && strings.Contains(msgs[1].Reasoning, "step two")
	})
	for range 5 {
		tt.Frame()
	}
	if tt.HasText("step two") {
		t.Fatal("auto expand overrode manual collapse")
	}
	if err := tt.Click(m.LlmChatThought()); err != nil {
		t.Fatal(err)
	}
	frameUntil(t, tt, "reasoning expanded manually", func() bool {
		return tt.HasText("step two")
	})
	streamer.push(t, "answer")
	frameUntil(t, tt, "answer visible", func() bool {
		return tt.HasText("answer")
	})
	if !tt.HasText("step two") {
		t.Fatal("auto collapse overrode manual expand")
	}
	streamer.finish()
	frameUntil(t, tt, "stream done", func() bool {
		return !ctrl.Snapshot().Streaming
	})
	if !tt.HasText("step two") {
		t.Fatal("manual expand did not persist after stream ended")
	}
}

func TestReasoningRendersAsPlainText(t *testing.T) {
	p := &fakePlatform{area: Rect{Width: 1200, Height: 800}}
	streamer := newScriptedStreamer()
	rt, ctrl, _ := newTestRuntimeWithSettings(t, &fakeHost{}, p, streamer)
	configureTestProvider(t, ctrl)
	if _, err := ctrl.OpenAgent("explain", ""); err != nil {
		t.Fatal(err)
	}
	tt := mountView(t, rt)
	m := locales.In("zh-Hans")
	frameUntil(t, tt, "composer", func() bool {
		_, ok := tt.Find(m.LlmChatComposerLabel())
		return ok
	})
	if err := ctrl.Send("question"); err != nil {
		t.Fatal(err)
	}
	streamer.pushReasoning(t, "# heading\n\n- item one\n- item two")
	frameUntil(t, tt, "raw reasoning text", func() bool {
		return tt.HasText("# heading") && tt.HasText("- item one")
	})
	streamer.finish()
	frameUntil(t, tt, "stream done", func() bool {
		return !ctrl.Snapshot().Streaming
	})
}

func TestExpandingReasoningDoesNotAutoScrollBottom(t *testing.T) {
	p := &fakePlatform{area: Rect{Width: 1200, Height: 800}}
	streamer := newScriptedStreamer()
	rt, ctrl, _ := newTestRuntimeWithSettings(t, &fakeHost{}, p, streamer)
	configureTestProvider(t, ctrl)
	if _, err := ctrl.OpenAgent("explain", ""); err != nil {
		t.Fatal(err)
	}
	tt := mountView(t, rt)
	m := locales.In("zh-Hans")
	frameUntil(t, tt, "composer", func() bool {
		_, ok := tt.Find(m.LlmChatComposerLabel())
		return ok
	})
	if err := ctrl.Send("question\n\n" + strings.Repeat("history question line\n\n", 30)); err != nil {
		t.Fatal(err)
	}
	streamer.pushReasoning(t, strings.Repeat("reason line\n", 40))
	streamer.push(t, "short answer\n\ntailanswer")
	streamer.finish()
	frameUntil(t, tt, "tail visible at bottom", func() bool {
		r, ok := tt.Find("tailanswer")
		c, _ := tt.Find(m.LlmChatComposerLabel())
		return ok && r.Y+r.H <= c.Y
	})
	if err := tt.Click(m.LlmChatThought()); err != nil {
		t.Fatal(err)
	}
	frameUntil(t, tt, "scroll button after expanding", func() bool {
		_, ok := tt.Find(m.LlmChatScrollBottom())
		return ok
	})
	if r, ok := tt.Find("tailanswer"); ok {
		c, _ := tt.Find(m.LlmChatComposerLabel())
		if r.Y+r.H <= c.Y {
			t.Fatalf("expanded reasoning auto-scrolled to bottom: tail=%+v composer=%+v", r, c)
		}
	}
}
