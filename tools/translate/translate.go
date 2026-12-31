//go:generate go tool mygo generate .

package translate

import (
	"errors"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
	"my-tools/tools/translate/adapter"
	"my-tools/tools/translate/adapter/tinytranslate"
	"my-tools/tools/translate/controller"
	"my-tools/tools/translate/locales"
	"my-tools/tools/translate/views/content"
	"my-tools/tools/translate/views/setting"
)

func Tool() tool.Definition {
	registry, err := adapter.NewRegistry(tinytranslate.NewFactory())
	if err != nil {
		panic(err)
	}
	return tool.Definition{
		ID:      controller.ToolID,
		Icon:    "languages",
		Name:    locales.TranslateTitle,
		Summary: locales.TranslateSummary,
		Tags: func() []string {
			return []string{locales.TranslateTagLocal()}
		},
		Settings: controller.SettingsModel{Registry: registry},
		Open: func(env tool.Env) (tool.Controller, error) {
			if env.Settings == nil {
				return nil, errors.New("translate: settings service is unavailable")
			}
			if env.DataDir == "" {
				return nil, errors.New("translate: user data directory is unavailable")
			}
			return controller.New(env.Ctx, env.Settings, registry, env.DataDir, nil)
		},
		SettingView: func(settings *appsettings.Controller) func() {
			return setting.View(settings, controller.SettingsModel{Registry: registry})
		},
		ContentView: func(ctrl tool.Controller, host tool.Host) (func(), bool) {
			c, ok := ctrl.(*controller.Controller)
			if !ok {
				return nil, false
			}
			return content.Page(c, host), true
		},
	}
}
