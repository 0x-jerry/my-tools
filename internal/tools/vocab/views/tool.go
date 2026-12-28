package views

import (
	appsettings "my-tools/internal/settings"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab"
	"my-tools/internal/tools/vocab/controller"
	"my-tools/internal/tools/vocab/views/content"
	"my-tools/internal/tools/vocab/views/setting"
)

// Tool is the vocabulary tool definition with its views attached.
func Tool() tool.Definition {
	def := vocab.Tool()
	def.ContentView = func(ctrl tool.Controller, confirm tool.ConfirmHandler, audio tool.AudioPlayer) (func(), bool) {
		c, ok := ctrl.(*controller.Controller)
		if !ok {
			return nil, false
		}
		return content.Vocab(c, confirm, audio), true
	}
	def.SettingView = func(ctrl *appsettings.Controller) func() {
		return setting.Setting(ctrl, controller.SettingsModel{})
	}
	return def
}
