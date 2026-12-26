package tool

import (
	"context"
	"database/sql"

	"my-tools/internal/dictionary"
)

// AudioPlayer plays a remote pronunciation without involving the UI.
type AudioPlayer interface {
	Play(ctx context.Context, url string) error
}

// Env is what a tool receives when it is opened.
type Env struct {
	Ctx        context.Context
	DataDir    string
	DB         func(context.Context) (*sql.DB, error)
	Dictionary *dictionary.Registry
	Audio      AudioPlayer
}

// Controller is the non-UI handle of an opened tool.
type Controller interface {
	Dirty() bool
}

// Definition describes a tool without opening it.
type Definition struct {
	ID      string
	Name    string
	Summary string
	Tags    []string
	Open    func(Env) (Controller, error)
}
