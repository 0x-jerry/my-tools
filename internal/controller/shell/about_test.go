package shell

import (
	"testing"

	"github.com/egoist/mygo"
)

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
