//go:generate go tool mygo generate .

package translate

import (
	"encoding/json"
	"errors"
	"strings"
	"sync"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
	"my-tools/tools/translate/adapter"
	"my-tools/tools/translate/adapter/tinytranslate"
	"my-tools/tools/translate/controller"
	"my-tools/tools/translate/link"
	"my-tools/tools/translate/locales"
	"my-tools/tools/translate/views/content"
	"my-tools/tools/translate/views/setting"
	"my-tools/tools/translate/views/window"
)

type floatingRuntime interface {
	Open(string) error
	Stop()
}

type runtimeState struct {
	mu  sync.Mutex
	win floatingRuntime
}

func (s *runtimeState) set(rt floatingRuntime) {
	s.mu.Lock()
	s.win = rt
	s.mu.Unlock()
}

func (s *runtimeState) get() floatingRuntime {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.win
}

func (s *runtimeState) clear(rt floatingRuntime) {
	s.mu.Lock()
	if s.win == rt {
		s.win = nil
	}
	s.mu.Unlock()
}

func Tool() tool.Definition {
	return toolDefinition(&runtimeState{})
}

func toolDefinition(state *runtimeState) tool.Definition {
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
		NativeLink: func(data json.RawMessage) (string, error) {
			parsed, err := link.ParseData(data)
			if err != nil {
				return "", err
			}
			return link.URL(parsed.Text)
		},
		DeepLink: func(req tool.LinkRequest, _ tool.Host) {
			parsed, ok := link.Parse(req.Query)
			if !ok {
				return
			}
			if rt := state.get(); rt != nil {
				_ = rt.Open(parsed.Text)
			}
		},
		Open: func(env tool.Env) (tool.Controller, error) {
			if env.Settings == nil {
				return nil, errors.New("translate: settings service is unavailable")
			}
			if env.DataDir == "" {
				return nil, errors.New("translate: user data directory is unavailable")
			}
			return controller.New(env.Ctx, env.Settings, registry, env.DataDir, nil)
		},
		Activate: func(ctrl tool.Controller, host tool.Host) (func(), error) {
			c, ok := ctrl.(*controller.Controller)
			if !ok {
				return func() {}, nil
			}
			rt := window.New(c, host)
			state.set(rt)
			return func() {
				state.clear(rt)
				rt.Stop()
			}, nil
		},
		SettingView: func(settings *appsettings.Controller) func() {
			return setting.View(settings, controller.SettingsModel{Registry: registry})
		},
		ContentView: func(ctrl tool.Controller, host tool.Host) (func(), bool) {
			c, ok := ctrl.(*controller.Controller)
			if !ok {
				return nil, false
			}
			return content.Page(c, host, func(text string) {
				if rt := state.get(); rt != nil {
					_ = rt.Open(text)
				}
			}), true
		},
		ToolbarActions: func(tool.Controller) []tool.ToolbarAction {
			return []tool.ToolbarAction{{
				ID:          "translate-selection",
				Name:        locales.TranslateToolbarName,
				Description: locales.TranslateToolbarDescription,
				Run: func(req tool.ActionRequest, _ tool.Host) error {
					if strings.TrimSpace(req.Selection) == "" {
						return nil
					}
					rt := state.get()
					if rt == nil {
						return errors.New(locales.TranslateFloatingUnavailable())
					}
					if err := rt.Open(req.Selection); err != nil {
						return errors.New(locales.TranslateFloatingUnavailable())
					}
					return nil
				},
			}}
		},
	}
}
