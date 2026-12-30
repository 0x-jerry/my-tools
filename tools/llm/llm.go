//go:generate go tool mygo generate .

package llm

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/database"
	"my-tools/internal/tool"
	"my-tools/tools/llm/ai"
	"my-tools/tools/llm/controller"
	"my-tools/tools/llm/link"
	"my-tools/tools/llm/locales"
	"my-tools/tools/llm/store"
	"my-tools/tools/llm/views/content"
	"my-tools/tools/llm/views/setting"
	"my-tools/tools/llm/views/window"
)

const toolID = controller.ToolID

type runtimeState struct {
	mu  sync.Mutex
	win *window.Runtime
}

func (s *runtimeState) set(rt *window.Runtime) {
	s.mu.Lock()
	s.win = rt
	s.mu.Unlock()
}

func (s *runtimeState) get() *window.Runtime {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.win
}

func (s *runtimeState) clear(rt *window.Runtime) {
	s.mu.Lock()
	if s.win == rt {
		s.win = nil
	}
	s.mu.Unlock()
}

func Tool() tool.Definition {
	state := &runtimeState{}
	return tool.Definition{
		ID:      toolID,
		Icon:    "message-square-more",
		Name:    locales.LlmTitle,
		Summary: locales.LlmSummary,
		Tags: func() []string {
			return []string{locales.LlmTagChat(), locales.LlmTagPrompt(), locales.LlmTagProvider()}
		},
		Settings: controller.SettingsModel{},
		Open: func(env tool.Env) (tool.Controller, error) {
			db, err := env.DB(env.Ctx)
			if err != nil {
				return nil, err
			}
			if err := database.Migrate(env.Ctx, db, toolID); err != nil {
				return nil, err
			}
			client := ai.NewClient()
			ctrl, err := controller.New(env.Ctx, store.New(db), env.Settings, client)
			if err != nil {
				client.CloseIdleConnections()
				return nil, err
			}
			return ctrl, nil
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
		ContentView: func(ctrl tool.Controller, host tool.Host) (func(), bool) {
			c, ok := ctrl.(*controller.Controller)
			if !ok {
				return nil, false
			}
			return content.Page(c, host, func() {
				if rt := state.get(); rt != nil {
					rt.Show()
				}
			}), true
		},
		SettingView: func(ctrl *appsettings.Controller) func() {
			return setting.Setting(ctrl)
		},
		ToolbarActions: func(ctrl tool.Controller) []tool.ToolbarAction {
			c, ok := ctrl.(*controller.Controller)
			if !ok || c == nil {
				return nil
			}
			prompts := c.Prompts()
			actions := make([]tool.ToolbarAction, 0, len(prompts))
			for _, p := range prompts {
				agent := p.Agent
				fallback := p.Name
				if strings.TrimSpace(fallback) == "" {
					fallback = agent
				}
				actions = append(actions, tool.ToolbarAction{
					ID: "agent-" + agent,
					Name: func() string {
						if current, ok := c.FindAgent(agent); ok && strings.TrimSpace(current.Name) != "" {
							return current.Name
						}
						return fallback
					},
					Description: locales.LlmToolbarActionDescription,
					Run: func(req tool.ActionRequest, host tool.Host) error {
						if _, ok := c.FindAgent(agent); !ok {
							return errors.New(locales.In("").LlmNoticeUnknownAgent(agent))
						}
						if host == nil {
							return fmt.Errorf("llm: host unavailable")
						}
						if !host.OpenLink(link.AgentURL(agent, req.Selection)) {
							return fmt.Errorf("llm: link handler unavailable")
						}
						return nil
					},
				})
			}
			return actions
		},
		DeepLink: func(req tool.LinkRequest, host tool.Host) {
			rawAgent := strings.TrimSpace(req.Query.Get("agent"))
			if rawAgent == "" {
				openPromptsNotice(host, controller.Notice{Kind: "missing-agent"})
				return
			}
			parsed, ok := link.Parse(req.Query)
			if !ok {
				openPromptsNotice(host, controller.Notice{Kind: "invalid-agent", Detail: rawAgent})
				return
			}
			rt := state.get()
			if rt != nil {
				if !rt.HasAgent(parsed.Agent) {
					openPromptsNotice(host, controller.Notice{Kind: "unknown-agent", Detail: parsed.Agent})
					return
				}
				rt.OpenAgent(parsed.Agent, parsed.Text)
				return
			}
			if host == nil {
				return
			}
			host.OpenTool(toolID, func(tc tool.Controller) {
				c, ok := tc.(*controller.Controller)
				if !ok {
					return
				}
				if _, err := c.OpenAgent(parsed.Agent, parsed.Text); err != nil {
					kind := "unknown-agent"
					if !errors.Is(err, controller.ErrAgentUnknown) {
						kind = "unknown-agent"
					}
					c.RequestPrompts(controller.Notice{Kind: kind, Detail: parsed.Agent})
				}
			})
		},
	}
}

func openPromptsNotice(host tool.Host, notice controller.Notice) {
	if host == nil {
		return
	}
	host.OpenTool(toolID, func(tc tool.Controller) {
		if c, ok := tc.(*controller.Controller); ok {
			c.RequestPrompts(notice)
		}
	})
}
