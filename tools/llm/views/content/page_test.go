package content

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/database"
	"my-tools/internal/tool"
	"my-tools/tools/llm/ai"
	"my-tools/tools/llm/controller"
	"my-tools/tools/llm/model"
	"my-tools/tools/llm/store"
)

type pageHost struct {
	mu     sync.Mutex
	target tool.Controller
}

func (h *pageHost) Confirm(req tool.ConfirmRequest, action func()) {
	if action != nil {
		action()
	}
}
func (h *pageHost) OpenTool(id string, apply func(tool.Controller)) {
	h.mu.Lock()
	target := h.target
	h.mu.Unlock()
	if target != nil && apply != nil {
		apply(target)
	}
}
func (h *pageHost) Activate()                         {}
func (h *pageHost) CloseTray()                        {}
func (h *pageHost) Audio() tool.AudioPlayer           { return nil }
func (h *pageHost) OpenLink(string) bool              { return false }
func (h *pageHost) OpenExternal(string) error         { return nil }
func (h *pageHost) ActionCatalog() tool.ActionCatalog { return nil }
func (h *pageHost) Settings() *appsettings.Controller { return nil }
func (h *pageHost) OpenSettings(string)               {}

type pageStreamer struct{}

func (pageStreamer) Stream(_ context.Context, _ ai.Request, onDelta func(ai.Delta)) error {
	onDelta(ai.Delta{Content: "answer"})
	return nil
}
func (pageStreamer) Models(context.Context, string, string) ([]string, error) { return nil, nil }
func (pageStreamer) CloseIdleConnections()                                    {}

func openPageController(t *testing.T, seed func(context.Context, *store.Store)) *controller.Controller {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)
	t.Cleanup(func() { _ = db.Close() })
	ctx := context.Background()
	if err := database.Migrate(ctx, db, controller.ToolID); err != nil {
		t.Fatal(err)
	}
	st := store.New(db)
	if seed != nil {
		seed(ctx, st)
	}
	ctrl, err := controller.New(ctx, st, nil, pageStreamer{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ctrl.Close() })
	return ctrl
}

func newPageController(t *testing.T) *controller.Controller {
	t.Helper()
	ctrl := openPageController(t, nil)
	ctrl.EditProviderDraft(1)
	ctrl.SetProviderDraft(controller.ProviderDraft{ID: 1, Name: "OpenAI", BaseURL: "https://api.openai.com/v1", APIKey: "k", Model: "m"})
	if err := ctrl.SaveProviderDraft(); err != nil {
		t.Fatal(err)
	}
	ctrl.CancelProviderDraft()
	if _, err := ctrl.OpenAgent("explain", "hello"); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		snap := ctrl.Snapshot()
		if !snap.Streaming && len(snap.Messages) == 2 && snap.Messages[1].Content == "answer" {
			return ctrl
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("stream did not finish")
	return nil
}

func TestPageShowsChatsPromptsAndProviders(t *testing.T) {
	ctrl := newPageController(t)
	host := &pageHost{target: ctrl}
	openedWindow := false
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Page(ctrl, host, func() { openedWindow = true })()
		})
	}
	tt := ui.NewTester(view, 1200, 800)
	wait := func(what string, cond func() bool) {
		t.Helper()
		for range 10000 {
			tt.Frame()
			if cond() {
				return
			}
		}
		t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
	}
	wait("chat answer", func() bool { return tt.HasText("answer") })
	if err := tt.Click("在悬浮窗打开"); err != nil {
		t.Fatal(err)
	}
	if !openedWindow {
		t.Fatal("open floating window button did not trigger callback")
	}
	if err := tt.Click("新建会话"); err != nil {
		t.Fatal(err)
	}
	wait("new chat prompt dialog", func() bool { return tt.HasText("选择一个提示词") && tt.HasText("开始会话") })
	if err := tt.Click("选择一个提示词"); err != nil {
		t.Fatal(err)
	}
	for range 100 {
		tt.Frame()
		if _, ok := tt.Find("Explain"); ok {
			break
		}
	}
	if err := tt.Click("Explain"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("开始会话"); err != nil {
		t.Fatal(err)
	}
	wait("new chat", func() bool {
		snap := ctrl.Snapshot()
		return snap.Chat.Title == "新会话" && snap.Chat.PromptID != 0 && snap.Prompt.ID == snap.Chat.PromptID && len(snap.Messages) == 0 && len(snap.Chats) == 2
	})
	if err := tt.Click("提示词"); err != nil {
		t.Fatal(err)
	}
	wait("prompt list", func() bool { return tt.HasText("Explain") && tt.HasText("新增提示词") })
	if err := tt.Click("Explain"); err != nil {
		t.Fatal(err)
	}
	wait("prompt form", func() bool {
		return tt.HasText("系统提示词") && !tt.HasText("Agent 标识") && !tt.HasText("图标")
	})
	if err := tt.Click("服务商"); err != nil {
		t.Fatal(err)
	}
	wait("provider list", func() bool { return tt.HasText("OpenAI") && tt.HasText("刷新模型列表") == false })
	if err := tt.Click("OpenAI"); err != nil {
		t.Fatal(err)
	}
	wait("provider form", func() bool { return tt.HasText("Base URL") && tt.HasText("模型") })
}

func TestChatListLoadsMoreOnScroll(t *testing.T) {
	ctrl := openPageController(t, func(ctx context.Context, st *store.Store) {
		for i := 1; i <= 45; i++ {
			chat := model.Chat{Title: fmt.Sprintf("Chat %02d", i)}
			if err := st.CreateChat(ctx, &chat); err != nil {
				t.Fatal(err)
			}
		}
	})
	host := &pageHost{target: ctrl}
	view := func() {
		ui.Themed(components.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Page(ctrl, host, func() {})()
		})
	}
	tt := ui.NewTester(view, 1200, 800)
	wait := func(what string, cond func() bool) {
		t.Helper()
		for range 10000 {
			tt.Frame()
			if cond() {
				return
			}
		}
		t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
	}
	wait("first page", func() bool {
		return len(ctrl.Snapshot().Chats) == 30 && tt.HasText("Chat 45") && !tt.HasText("Chat 15") && !tt.HasText("已加载全部会话")
	})
	tt.Scroll(ui.Point{X: 150, Y: 500}, 0, 2000)
	wait("more chats", func() bool {
		return len(ctrl.Snapshot().Chats) == 45 && tt.HasText("Chat 01") && tt.HasText("已加载全部会话")
	})
}
