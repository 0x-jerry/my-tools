//go:generate go tool mygo generate .

package tts

import (
	"errors"

	"my-tools/internal/tool"
	ttsaudio "my-tools/tools/tts/audio"
	"my-tools/tools/tts/controller"
	"my-tools/tools/tts/locales"
	"my-tools/tools/tts/mili"
	"my-tools/tools/tts/views/content"
	"my-tools/tools/tts/views/setting"
)

func Tool() tool.Definition {
	catalog := mili.DefaultCatalog()
	voices := voiceOptions(catalog)
	model := controller.SettingsModel{Voices: voices}
	return tool.Definition{
		ID:      controller.ToolID,
		Icon:    "volume",
		Name:    locales.TtsTitle,
		Summary: locales.TtsSummary,
		Tags: func() []string {
			return []string{locales.TtsTagLocal()}
		},
		Settings: model,
		Open: func(env tool.Env) (tool.Controller, error) {
			if env.Settings == nil {
				return nil, errors.New("tts: settings service is unavailable")
			}
			if env.DataDir == "" {
				return nil, errors.New("tts: user data directory is unavailable")
			}
			manager := mili.NewManager(env.DataDir, catalog)
			return controller.New(env.Ctx, controller.Options{
				Settings: env.Settings,
				Manager:  manager,
				NewEngine: func() (controller.Engine, error) {
					paths, err := manager.Paths()
					if err != nil {
						return nil, err
					}
					return mili.NewEngine(paths, catalog)
				},
				Player: ttsaudio.NewPlayer(),
				Voices: voices,
			})
		},
		SettingView: func(settings tool.Settings) func() {
			return setting.View(settings, model)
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

func voiceOptions(catalog mili.Catalog) []controller.VoiceOption {
	out := make([]controller.VoiceOption, 0, len(catalog.Voices))
	for _, v := range catalog.Voices {
		out = append(out, controller.VoiceOption{ID: v.ID, Name: v.Name})
	}
	return out
}
