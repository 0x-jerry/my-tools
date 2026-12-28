package setting

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	appsettings "my-tools/internal/settings"
	"my-tools/internal/tools/vocab/controller"
)

func openVocabSettings(t *testing.T, ctrl *appsettings.Controller) *ui.Tester {
	t.Helper()
	view := func() {
		ui.Themed(components.LightTheme()).Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
		).Children(func() {
			Setting(ctrl, controller.SettingsModel{})()
		})
	}
	return ui.NewTester(view, 1000, 900)
}

func waitVocabSettings(t *testing.T, tt *ui.Tester, what string, cond func() bool) {
	t.Helper()
	for i := 0; i < 10000; i++ {
		tt.Frame()
		if cond() {
			return
		}
	}
	t.Fatalf("timed out waiting for %s; texts=%v", what, tt.Texts())
}

func TestVocabSettingsPersistsTargetLanguageAndDictionaries(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	tt := openVocabSettings(t, ctrl)

	waitVocabSettings(t, tt, "vocab settings", func() bool {
		return tt.HasText("目标语言") && tt.HasText("系统语言") && tt.HasText("启用词典") &&
			tt.HasText("新华词典") && tt.HasText("剑桥词典") && tt.HasText("英语") && tt.HasText("中文")
	})
	if err := tt.Click("目标语言选择"); err != nil {
		t.Fatal(err)
	}
	waitVocabSettings(t, tt, "target language options", func() bool { return tt.HasText("英语") && tt.HasText("中文") })
	if err := tt.Click("中文"); err != nil {
		t.Fatal(err)
	}
	waitVocabSettings(t, tt, "saved target language", func() bool {
		settings, err := controller.ParseSettings(ctrl.ToolSettings("vocab"))
		return err == nil && settings.TargetLanguage == controller.TargetLanguageChinese
	})

	if err := tt.Click("新华词典"); err != nil {
		t.Fatal(err)
	}
	waitVocabSettings(t, tt, "saved dictionaries", func() bool {
		settings, err := controller.ParseSettings(ctrl.ToolSettings("vocab"))
		return err == nil && len(settings.Dictionaries) == 1 && settings.Dictionaries[0] == controller.DictionaryCambridge
	})
	saved, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	var settings controller.Settings
	if err := json.Unmarshal(saved.ToolSettings["vocab"], &settings); err != nil {
		t.Fatal(err)
	}
	if settings.TargetLanguage != controller.TargetLanguageChinese || len(settings.Dictionaries) != 1 || settings.Dictionaries[0] != controller.DictionaryCambridge {
		t.Fatalf("saved vocab settings = %+v", settings)
	}
}

func TestVocabSettingsRollsBackOnSaveFailure(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "blocked")
	if err := os.WriteFile(blocked, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(controller.DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	prefs := appsettings.DefaultPreferences()
	prefs.ToolSettings = map[string]json.RawMessage{"vocab": raw}
	ctrl := appsettings.NewController(appsettings.NewStore(blocked), prefs)
	tt := openVocabSettings(t, ctrl)

	waitVocabSettings(t, tt, "vocab settings", func() bool { return tt.HasText("新华词典") && tt.HasText("剑桥词典") })
	if err := tt.Click("新华词典"); err != nil {
		t.Fatal(err)
	}
	waitVocabSettings(t, tt, "save error", func() bool {
		return ctrl.Message() != ""
	})
	tt.Frame()
	settings, err := controller.ParseSettings(ctrl.ToolSettings("vocab"))
	if err != nil {
		t.Fatal(err)
	}
	if len(settings.Dictionaries) != 2 {
		t.Fatalf("dictionaries changed after failed save: %v", settings.Dictionaries)
	}
	info, ok := tt.AccessByRole(ui.RoleCheckBox, "新华词典")
	if !ok || !info.Checked {
		t.Fatalf("old dictionary selection not shown: %+v ok=%v", info, ok)
	}
}

func TestVocabSettingsFollowsLanguage(t *testing.T) {
	previous := components.SelectedLanguage()
	components.SelectLanguage("")
	t.Cleanup(func() { components.SelectLanguage(previous) })
	dir := t.TempDir()
	ctrl := appsettings.NewController(appsettings.NewStore(dir), appsettings.DefaultPreferences())
	tt := openVocabSettings(t, ctrl)
	waitVocabSettings(t, tt, "vocab settings", func() bool { return tt.HasText("目标语言") })

	tt.SetLocale("en")
	waitVocabSettings(t, tt, "english vocab settings", func() bool {
		return tt.HasText("Target language") && tt.HasText("Enabled dictionaries") &&
			tt.HasText("Cambridge Dictionary") && tt.HasText("Xinhua Dictionary")
	})
}
