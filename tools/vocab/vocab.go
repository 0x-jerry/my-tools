//go:generate go tool mygo generate .

package vocab

import (
	"encoding/json"
	"net/http"
	"strings"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/database"
	"my-tools/internal/tool"
	"my-tools/tools/vocab/controller"
	"my-tools/tools/vocab/locales"
	"my-tools/tools/vocab/views/content"
	"my-tools/tools/vocab/views/setting"
	"my-tools/tools/vocab/views/tray"
)

// OpenDraftFromToolbar opens the vocab page with an unsaved draft.
func OpenDraftFromToolbar(host tool.Host, word string) {
	if host == nil {
		return
	}
	host.OpenTool(toolID, func(ctrl tool.Controller) {
		c, ok := ctrl.(*controller.Controller)
		if !ok {
			return
		}
		OpenDraft(c, word, host)
	})
}

// Tool is the vocab tool definition registered by tools.
func Tool() tool.Definition {
	return tool.Definition{
		ID:      toolID,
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
		DeepLink: func(req tool.LinkRequest, host tool.Host) {
			word, ok := ParseVocabAdd(req.Query)
			if !ok {
				return
			}
			OpenDraftFromToolbar(host, word)
		},
		ToolbarActions: func(tool.Controller) []tool.ToolbarAction {
			return []tool.ToolbarAction{{
				ID:          "add",
				Name:        locales.VocabToolbarAddName,
				Description: locales.VocabToolbarAddDescription,
				Run: func(req tool.ActionRequest, host tool.Host) error {
					if strings.TrimSpace(req.Selection) == "" {
						return nil
					}
					OpenDraftFromToolbar(host, req.Selection)
					return nil
				},
			}}
		},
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
				host.OpenTool(toolID, func(ctrl tool.Controller) {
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
			if err := database.Migrate(env.Ctx, db, toolID); err != nil {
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
					settings, err := controller.ParseSettings(env.Settings.ToolSettings(toolID))
					if err != nil {
						settings = controller.DefaultSettings()
					}
					ctrl.Configure(settings.Dictionaries, string(settings.TargetLanguage), settings.PageSize)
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
