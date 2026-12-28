package tool

import (
	"context"
	"database/sql"

	appsettings "my-tools/internal/settings"
)

// AudioPlayer plays a remote pronunciation without involving the UI.
type AudioPlayer interface {
	Play(ctx context.Context, url string) error
}

// Env is what a tool receives when it is opened.
type Env struct {
	Ctx      context.Context
	DataDir  string
	DB       func(context.Context) (*sql.DB, error)
	Audio    AudioPlayer
	Settings *appsettings.Controller
}

// Controller is the non-UI handle of an opened tool.
type Controller interface {
	Dirty() bool
}

// Definition describes a tool without opening it.
type Definition struct {
	ID      string
	Name    func() string
	Summary func() string
	Tags    func() []string
	Open    func(Env) (Controller, error)
}
