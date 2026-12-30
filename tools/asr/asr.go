//go:generate go tool mygo generate .

package asr

import (
	"errors"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
	"my-tools/tools/asr/adapter"
	"my-tools/tools/asr/adapter/tinyasr"
	tinyasrviews "my-tools/tools/asr/adapter/tinyasr/views"
	"my-tools/tools/asr/controller"
	"my-tools/tools/asr/locales"
	"my-tools/tools/asr/runtime"
	"my-tools/tools/asr/views/content"
	"my-tools/tools/asr/views/overlay"
	"my-tools/tools/asr/views/setting"
)

// Tool returns the ASR tool definition without downloading or opening devices.
func Tool() tool.Definition {
	ui := tinyasrviews.New()
	registry, _ := adapter.NewRegistry(tinyasr.Factory{UI: ui})
	return tool.Definition{
		ID:      controller.ToolID,
		Icon:    "mic",
		Name:    locales.AsrTitle,
		Summary: locales.AsrSummary,
		Tags: func() []string {
			return []string{locales.AsrTagLocal()}
		},
		Settings: controller.SettingsModel{Adapters: registry.Specs()},
		Open: func(env tool.Env) (tool.Controller, error) {
			if env.Settings == nil {
				return nil, errors.New("asr: settings service is unavailable")
			}
			if env.DataDir == "" {
				return nil, errors.New("asr: user data directory is unavailable")
			}
			return controller.NewWithRegistry(env.Ctx, env.Settings, registry, env.DataDir)
		},
		Activate: func(ctrl tool.Controller, _ tool.Host) (func(), error) {
			c, ok := ctrl.(*controller.Controller)
			if !ok {
				return nil, errors.New("asr: invalid controller")
			}
			runtimeStop, err := runtime.Activate(c)
			if err != nil {
				return nil, err
			}
			overlayStop := overlay.Activate(c)
			return func() {
				overlayStop()
				runtimeStop()
			}, nil
		},
		SettingView: func(settings *appsettings.Controller) func() {
			return setting.Setting(settings, registry.Specs(), ui)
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
