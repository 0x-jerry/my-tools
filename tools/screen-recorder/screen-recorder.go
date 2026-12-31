//go:generate go tool mygo generate .

package screenrecorder

import (
	"errors"

	"my-tools/internal/tool"
	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/locales"
	"my-tools/tools/screen-recorder/views/content"
	"my-tools/tools/screen-recorder/views/runtime"
)

// Tool returns the screen recorder tool definition.
func Tool() tool.Definition {
	return tool.Definition{
		ID:      controller.ToolID,
		Icon:    "video",
		Name:    locales.ScrTitle,
		Summary: locales.ScrSummary,
		Tags: func() []string {
			return []string{locales.ScrTag()}
		},
		Settings: controller.SettingsModel{},
		Open: func(env tool.Env) (tool.Controller, error) {
			if env.Settings == nil {
				return nil, errors.New("screen-recorder: settings service is unavailable")
			}
			return controller.New(env.Ctx, env.Settings)
		},
		Activate: func(ctrl tool.Controller, _ tool.Host) (func(), error) {
			c, ok := ctrl.(*controller.Controller)
			if !ok {
				return nil, errors.New("screen-recorder: invalid controller")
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
	}
}
