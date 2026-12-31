package runtime

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"testing"

	"github.com/egoist/mygo/transfer"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/database"
	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/controller"
	"my-tools/tools/selection-toolbar/selection"
	"my-tools/tools/selection-toolbar/selection/placement"
)

type fakeWindow struct {
	mu            sync.Mutex
	visible       bool
	closed        bool
	invalidated   int
	blur          func()
	contains      bool
	layout        WindowLayout
	lastW, lastH  int
	anchor        placement.Rect
	hasAnchor     bool
	inactiveShows int
	focusCalls    int
}

func (w *fakeWindow) Show() {
	w.mu.Lock()
	w.visible = true
	w.mu.Unlock()
}
func (w *fakeWindow) ShowInactive() {
	w.mu.Lock()
	w.visible = true
	w.inactiveShows++
	w.mu.Unlock()
}
func (w *fakeWindow) Hide() {
	w.mu.Lock()
	w.visible = false
	w.mu.Unlock()
}
func (w *fakeWindow) Focus() {
	w.mu.Lock()
	w.focusCalls++
	w.mu.Unlock()
}
func (w *fakeWindow) Close() {
	w.Destroy()
}
func (w *fakeWindow) Destroy() {
	w.mu.Lock()
	w.closed = true
	w.visible = false
	w.mu.Unlock()
}
func (w *fakeWindow) Invalidate() {
	w.mu.Lock()
	w.invalidated++
	w.mu.Unlock()
}
func (w *fakeWindow) IsVisible() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.visible
}
func (w *fakeWindow) Place(layout WindowLayout, anchor placement.Rect, hasAnchor bool) {
	w.mu.Lock()
	w.layout = layout
	w.lastW, w.lastH = layout.Width, layout.Height
	w.anchor = anchor
	w.hasAnchor = hasAnchor
	w.mu.Unlock()
	w.Invalidate()
}
func (w *fakeWindow) Contains(int, int) bool { return w.contains }
func (w *fakeWindow) OnBlur(fn func())       { w.blur = fn }

type fakePlatform struct {
	mu                   sync.Mutex
	win                  *fakeWindow
	selectionFn          func(selection.Selection)
	missFn               func(selection.Miss)
	selectionStop        bool
	gesture              bool
	mouseHook            bool
	releaseFn            func(selection.MouseRelease)
	clipboardText        string
	clipboardSeq         uint32
	targetProcessName    string
	snapshotErr          error
	snapshotCalls        int
	restoreCalls         int
	restoredText         string
	restoreErr           error
	sendCopyCalls        int
	sendCopyTarget       uintptr
	sendCopyErr          error
	copyChangesClipboard bool
	copyText             string
	modifiersDown        bool
	windowCreates        int
}

func newFakePlatform() *fakePlatform {
	return &fakePlatform{}
}
func (p *fakePlatform) Post(fn func()) { fn() }
func (p *fakePlatform) SelectionStart(fn func(selection.Selection)) {
	p.selectionFn = fn
}
func (p *fakePlatform) SelectionMiss(fn func(selection.Miss)) {
	p.missFn = fn
}
func (p *fakePlatform) SelectionStop() {
	p.selectionStop = true
	p.selectionFn = nil
	p.missFn = nil
	p.mouseHook = false
}
func (p *fakePlatform) SetGesture(on bool)   { p.gesture = on }
func (p *fakePlatform) SetMouseHook(on bool) { p.mouseHook = on }
func (p *fakePlatform) OnRelease(fn func(selection.MouseRelease)) {
	p.releaseFn = fn
}
func (p *fakePlatform) ReadClipboard() string { return p.clipboardText }
func (p *fakePlatform) ClipboardSnapshot() (transfer.Data, error) {
	p.snapshotCalls++
	if p.snapshotErr != nil {
		return transfer.Data{}, p.snapshotErr
	}
	return transfer.TextData(p.clipboardText), nil
}
func (p *fakePlatform) RestoreClipboard(data transfer.Data) error {
	p.restoreCalls++
	if p.restoreErr != nil {
		return p.restoreErr
	}
	raw, err := data.Read(transfer.Text)
	p.clipboardText = string(raw)
	p.restoredText = p.clipboardText
	if err == nil {
		p.clipboardSeq++
	}
	return err
}
func (p *fakePlatform) ClipboardSequence() uint32 { return p.clipboardSeq }
func (p *fakePlatform) TargetProcessName(uintptr) string {
	return p.targetProcessName
}
func (p *fakePlatform) SendCopy(target uintptr) error {
	p.sendCopyCalls++
	p.sendCopyTarget = target
	if p.sendCopyErr != nil {
		return p.sendCopyErr
	}
	if p.copyChangesClipboard {
		p.clipboardText = p.copyText
		p.clipboardSeq++
	}
	return nil
}
func (p *fakePlatform) ModifiersDown() bool { return p.modifiersDown }
func (p *fakePlatform) NewWindow(func()) Window {
	p.windowCreates++
	p.win = &fakeWindow{}
	return p.win
}
func (p *fakePlatform) emitSelection(text string) {
	p.emitSelectionAt(selection.Selection{Text: text})
}
func (p *fakePlatform) emitSelectionAt(result selection.Selection) {
	if p.selectionFn != nil {
		p.selectionFn(result)
	}
}
func (p *fakePlatform) emitMiss(miss selection.Miss) {
	if p.missFn != nil {
		p.missFn(miss)
	}
}

type fakeCatalog struct {
	actions []tool.ActionInfo
	calls   []tool.ActionRequest
	err     error
}

func (c *fakeCatalog) Actions() []tool.ActionInfo { return c.actions }
func (c *fakeCatalog) Invoke(id string, req tool.ActionRequest) error {
	c.calls = append(c.calls, req)
	return c.err
}

type fakeHost struct {
	mu      sync.Mutex
	opened  []string
	ok      bool
	catalog *fakeCatalog
}

func (h *fakeHost) Confirm(tool.ConfirmRequest, func())    {}
func (h *fakeHost) OpenTool(string, func(tool.Controller)) {}
func (h *fakeHost) Activate()                              {}
func (h *fakeHost) CloseTray()                             {}
func (h *fakeHost) Audio() tool.AudioPlayer                { return nil }
func (h *fakeHost) OpenExternal(string) error              { return nil }
func (h *fakeHost) ActionCatalog() tool.ActionCatalog      { return h.catalog }
func (h *fakeHost) OpenLink(raw string) bool {
	h.mu.Lock()
	h.opened = append(h.opened, raw)
	h.mu.Unlock()
	return h.ok
}
func (h *fakeHost) Settings() *appsettings.Controller { return nil }

var _ tool.Host = (*fakeHost)(nil)

func openRuntimeStore(t *testing.T) *controller.ConfigStore {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Ping(); err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(context.Background(), db, controller.ToolID); err != nil {
		t.Fatal(err)
	}
	quick := appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
	return controller.NewConfigStore(controller.NewSQLiteStore(db), quick)
}

func newRuntimeTest(t *testing.T) (*Runtime, *controller.Controller, *fakePlatform, *fakeHost) {
	t.Helper()
	store := openRuntimeStore(t)
	ctrl, err := controller.NewController(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	platform := newFakePlatform()
	catalog := &fakeCatalog{actions: []tool.ActionInfo{{
		ID: "tool/test/run", Name: func() string { return "测试动作" }, Description: func() string { return "测试说明" },
	}}}
	host := &fakeHost{ok: true, catalog: catalog}
	ctrl.AddItem(controller.Item{Action: "tool/test/run", Label: "测试按钮", Config: []byte(`{}`), Enabled: true})
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	r, stop := activate(ctrl, host, platform)
	t.Cleanup(func() {
		stop()
		_ = ctrl.Close()
	})
	return r, ctrl, platform, host
}

var errFakeClipboard = errors.New("fake clipboard failure")
