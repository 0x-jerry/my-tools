//go:generate go tool mygo generate .

package vocab

import (
	"encoding/json"
	"net/http"

	"my-tools/internal/data"
	appsettings "my-tools/internal/settings"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab/controller"
	"my-tools/internal/tools/vocab/locales"
	"my-tools/internal/tools/vocab/views/content"
	"my-tools/internal/tools/vocab/views/setting"
	"my-tools/internal/tools/vocab/views/tray"
)

// Tool is the vocab tool definition registered by internal/tools.
func Tool() tool.Definition {
	return tool.Definition{
		ID:      "vocab",
		Icon:    "notebook-pen",
		Name:    locales.VocabTitle,
		Summary: locales.VocabSummary,
		Tags: func() []string {
			return []string{locales.VocabTagPronunciation(), locales.VocabTagDefinitions()}
		},
		Settings: controller.SettingsModel{},
		NativeLink: func(data json.RawMessage) (string, error) {
			word, err := ParseVocabAddData(data)
			if err != nil {
				return "", err
			}
			return VocabAddURL(word), nil
		},
		Links: []tool.LinkHandler{{
			Match: func(raw string) bool {
				_, ok := ParseVocabAdd(raw)
				return ok
			},
			Handle: func(raw string, host tool.Host) {
				word, ok := ParseVocabAdd(raw)
				if !ok || host == nil {
					return
				}
				host.OpenTool("vocab", func(ctrl tool.Controller) {
					c, ok := ctrl.(*controller.Controller)
					if !ok {
						return
					}
					OpenDraft(c, word, host)
				})
			},
		}},
		ContentView: func(ctrl tool.Controller, host tool.Host) (func(), bool) {
			c, ok := ctrl.(*controller.Controller)
			if !ok {
				return nil, false
			}
			return content.Vocab(c, host), true
		},
		SettingView: func(ctrl *appsettings.Controller) func() {
			return setting.Setting(ctrl, controller.SettingsModel{})
		},
		TrayView: func(host tool.Host) func() {
			return tray.View(tray.Props{OnAdd: func(term string) {
				host.OpenTool("vocab", func(ctrl tool.Controller) {
					c, ok := ctrl.(*controller.Controller)
					if !ok {
						return
					}
					OpenDraft(c, term, host)
				})
			}})
		},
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
