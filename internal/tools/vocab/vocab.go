package vocab

import (
	"net/http"

	"my-tools/internal/data"
	"my-tools/internal/tool"
	"my-tools/locales"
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
			ctrl, err := NewController(env.Ctx, NewStore(db), registry)
			if err != nil {
				client.CloseIdleConnections()
				return nil, err
			}
			var unwatch func()
			if env.Settings != nil {
				apply := func() {
					prefs := env.Settings.Preferences()
					ctrl.Configure(prefs.VocabDictionaries, string(prefs.VocabTargetLanguage))
				}
				apply()
				unwatch = env.Settings.Watch(apply)
			}
			ctrl.close = func() {
				client.CloseIdleConnections()
				if unwatch != nil {
					unwatch()
				}
			}
			return ctrl, nil
		},
	}
}
