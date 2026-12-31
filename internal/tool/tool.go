package tool

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/url"
)

// AudioPlayer plays a remote pronunciation without involving the UI.
type AudioPlayer interface {
	Play(ctx context.Context, url string) error
}

// ConfirmRequest describes a confirmation dialog without UI types.
type ConfirmRequest struct {
	Title        string
	Message      string
	ConfirmLabel string
	Danger       bool
}

// ConfirmHandler asks the user to confirm an action.
type ConfirmHandler func(ConfirmRequest, func())

// Host exposes shell capabilities to tools.
type Host interface {
	Confirm(ConfirmRequest, func())
	OpenTool(id string, apply func(Controller))
	Activate()
	CloseTray()
	Audio() AudioPlayer
	OpenLink(raw string) bool
	OpenExternal(raw string) error
	OpenSettings(section string)
	ActionCatalog() ActionCatalog
	Settings() Settings
}

// Closer releases resources owned by an opened controller.
type Closer interface {
	Close() error
}

// LeaveConfirmer lets a tool supply its own unsaved-changes prompt.
type LeaveConfirmer interface {
	LeaveConfirm() ConfirmRequest
}

// LinkRequest is the shell-parsed part of a tool deep link.
type LinkRequest struct {
	Query url.Values
}

// LinkHandler handles a deep link routed to its tool.
type LinkHandler func(LinkRequest, Host)

// Settings is the tool-scoped settings surface exposed by the application.
type Settings interface {
	ToolSettings(id string) json.RawMessage
	SetToolSettings(id string, raw json.RawMessage, normalize func(json.RawMessage) (json.RawMessage, error)) error
	Watch(fn func()) func()
}

// SettingsModel validates and normalizes a tool's persisted settings.
type SettingsModel interface {
	Defaults() json.RawMessage
	Normalize(json.RawMessage) (json.RawMessage, error)
}

// Env is what a tool receives when it is opened.
type Env struct {
	Ctx      context.Context
	DataDir  string
	DB       func(context.Context) (*sql.DB, error)
	Audio    AudioPlayer
	Settings Settings
}

// Controller is the non-UI handle of an opened tool.
type Controller interface {
	Dirty() bool
}

// Definition describes a tool without opening it.
type Definition struct {
	ID      string
	Icon    string
	Name    func() string
	Summary func() string
	Tags    func() []string
	Open    func(Env) (Controller, error)
	// Activate runs once after launch for enabled tools that own background hooks or windows.
	Activate       func(Controller, Host) (stop func(), err error)
	ContentView    func(Controller, Host) (func(), bool)
	SettingView    func(Settings) func()
	TrayView       func(Host) func()
	NativeLink     func(json.RawMessage) (string, error)
	DeepLink       LinkHandler
	ToolbarActions func(Controller) []ToolbarAction
	Settings       SettingsModel
}
