package window

import (
	"strings"
	"testing"

	"my-tools/internal/components/nativewindow"
	"my-tools/tools/llm/locales"
)

func TestStreamingRevealContinuesAfterDone(t *testing.T) {
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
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
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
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
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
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
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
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
	p := &fakePlatform{area: nativewindow.Rect{Width: 1200, Height: 800}}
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
