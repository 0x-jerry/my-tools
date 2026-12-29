package window

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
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
