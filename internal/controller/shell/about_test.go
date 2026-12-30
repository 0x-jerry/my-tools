package shell

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/controller/update"
	"my-tools/internal/tool"
)

type errorUpdateBackend struct{ err error }

func (b errorUpdateBackend) Check(context.Context) (update.Release, error) { return nil, b.err }
func (b errorUpdateBackend) Relaunch()                                     {}

func TestShowUpdateErrorOpensAboutDialog(t *testing.T) {
	reg, err := tool.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	s := New(reg, tool.Env{Ctx: context.Background()}, nil, nil)
	s.core.router.Transition = ui.PageNone
	ctrl := update.New(errorUpdateBackend{err: errors.New("offline")}, func(fn func()) { fn() }, time.Hour)
	s.SetUpdate(ctrl)
	ctrl.StartCheck()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) && ctrl.Snapshot().Err == nil {
		time.Sleep(time.Millisecond)
	}
	if ctrl.Snapshot().Err == nil {
		t.Fatal("update error not recorded")
	}
	tt := ui.NewTester(s.View(), 1000, 700)
	defer tt.Close()
	s.showUpdateError()
	waitUI(t, tt, "update error dialog", func() bool {
		return s.core.router.Path() == "/about" && tt.HasText("更新错误详情") &&
			tt.HasText("检查更新失败：offline")
	})
}

func TestAboutPageOpensFromSidebar(t *testing.T) {
	oldVersion := mygo.App.Version()
	mygo.App.SetVersion("9.9.9")
	t.Cleanup(func() { mygo.App.SetVersion(oldVersion) })

	_, tt := openShellTester(t)
	if err := tt.Click("关于"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "about page", func() bool {
		return tt.HasText("版本 9.9.9") && tt.HasText("检查更新") && tt.HasText("日志")
	})
	for _, label := range []string{"检查更新", "查看许可证", "查看组件", "打开日志文件夹"} {
		if !tt.HasText(label) {
			t.Fatalf("missing %q: %v", label, tt.Texts())
		}
	}
}
