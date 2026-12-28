//go:generate go tool mygo generate .

package vocab

import (
	"net/http"

	"my-tools/internal/data"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab/controller"
	"my-tools/internal/tools/vocab/locales"
)

// Tool is the vocab tool definition registered by internal/tools.
func Tool() tool.Definition {
	return tool.Definition{
		ID:      "vocab",
		Name:    locales.VocabTitle,
		Summary: locales.VocabSummary,
		Tags: func() []string {
			return []string{locales.VocabTagPronunciation(), locales.VocabTagDefinitions()}
		},
		Settings: controller.SettingsModel{},
		Open: func(env tool.Env) (tool.Controller, error) {
			db, err := env.DB(env.Ctx)
			if err != nil {
				return nil, err
			}
			if err := data.Migrate(env.Ctx, db, "vocab"); err != nil {
				return nil, err
			}
			client := &http.Client{}
			registry, err := newDictionaryRegistry(client)
			if err != nil {
				return nil, err
			}
			ctrl, err := controller.NewController(env.Ctx, controller.NewStore(db), registry)
			if err != nil {
				client.CloseIdleConnections()
				return nil, err
			}
			var unwatch func()
			if env.Settings != nil {
				apply := func() {
					settings, err := controller.ParseSettings(env.Settings.ToolSettings("vocab"))
					if err != nil {
						settings = controller.DefaultSettings()
					}
					ctrl.Configure(settings.Dictionaries, string(settings.TargetLanguage))
				}
				apply()
				unwatch = env.Settings.Watch(apply)
			}
			ctrl.SetClose(func() {
				client.CloseIdleConnections()
				if unwatch != nil {
					unwatch()
				}
			})
			return ctrl, nil
		},
	}
}
