//go:generate go tool mygo generate .

package inputvisualizer

import (
	"errors"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
	"my-tools/tools/input-visualizer/controller"
	"my-tools/tools/input-visualizer/locales"
	"my-tools/tools/input-visualizer/views/content"
	"my-tools/tools/input-visualizer/views/runtime"
	"my-tools/tools/input-visualizer/views/setting"
)

// Tool returns the input visualizer tool definition.
func Tool() tool.Definition {
	return tool.Definition{
		ID:      controller.ToolID,
		Icon:    "keyboard",
		Name:    locales.IvTitle,
		Summary: locales.IvSummary,
		Tags: func() []string {
			return []string{locales.IvTagOverlay(), locales.IvTagKeyboard()}
		},
		Settings: controller.SettingsModel{},
		Open: func(env tool.Env) (tool.Controller, error) {
			if env.Settings == nil {
				return nil, errors.New("input-visualizer: settings service is unavailable")
			}
			return controller.New(env.Settings), nil
		},
		Activate: func(ctrl tool.Controller, _ tool.Host) (func(), error) {
			c, ok := ctrl.(*controller.Controller)
			if !ok {
				return nil, errors.New("input-visualizer: invalid controller")
			}
			return runtime.Activate(c), nil
		},
		ContentView: func(ctrl tool.Controller, host tool.Host) (func(), bool) {
			c, ok := ctrl.(*controller.Controller)
			if !ok {
				return nil, false
			}
			return content.Page(c, host), true
		},
		SettingView: func(settings *appsettings.Controller) func() {
			return setting.Setting(settings)
		},
	}
}
