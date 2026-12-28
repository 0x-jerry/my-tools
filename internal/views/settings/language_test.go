package settings

import (
	"testing"

	appsettings "my-tools/internal/controller/settings"
)

func TestSettingsPageLanguageSystemAndPersistence(t *testing.T) {
	dir := t.TempDir()
	store := appsettings.NewStore(dir)
	ctrl := appsettings.NewController(store, appsettings.DefaultPreferences())
	tt := openPage(t, ctrl)

	waitFor(t, tt, "settings page", func() bool {
		return tt.HasText("设置") && tt.HasText("系统语言")
	})
	tt.SetLocale("en")
	waitFor(t, tt, "system english", func() bool {
		return tt.HasText("Settings") && tt.HasText("Language")
	})
	tt.SetLocale("")
	waitFor(t, tt, "system fallback chinese", func() bool {
		return tt.HasText("设置") && !tt.HasText("Settings")
	})
	tt.SetLocale("fr")
	waitFor(t, tt, "unsupported system fallback chinese", func() bool {
		return tt.HasText("设置") && !tt.HasText("Settings")
	})
	tt.SetLocale("")

	if err := tt.Click("语言选择"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "language options", func() bool { return tt.HasText("English") })
	if err := tt.Click("English"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "english page", func() bool {
		return ctrl.Language() == appsettings.LanguageEnglish && tt.HasText("Settings") && tt.HasText("Font size")
	})
	saved, err := store.Load()
	if err != nil || saved.Language != appsettings.LanguageEnglish {
		t.Fatalf("saved = %+v, %v", saved, err)
	}

	if err := tt.Click("Language"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "english language options", func() bool { return tt.HasText("System") })
	if err := tt.Click("中文"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "chinese page", func() bool {
		return ctrl.Language() == appsettings.LanguageChinese && tt.HasText("设置") && tt.HasText("字体大小")
	})
	saved, err = store.Load()
	if err != nil || saved.Language != appsettings.LanguageChinese {
		t.Fatalf("saved = %+v, %v", saved, err)
	}

	if err := tt.Click("语言选择"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "system option", func() bool { return tt.HasText("系统语言") })
	if err := tt.Click("系统语言"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, tt, "system preference", func() bool {
		return ctrl.Language() == appsettings.LanguageSystem && tt.HasText("设置")
	})
	saved, err = store.Load()
	if err != nil || saved.Language != appsettings.LanguageSystem {
		t.Fatalf("saved = %+v, %v", saved, err)
	}
}
