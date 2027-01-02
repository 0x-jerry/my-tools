package adapter

import (
	"context"
	"errors"
)

var (
	ErrUnsupported = errors.New("translate: unsupported language pair")
	ErrIncomplete  = errors.New("translate: model is not installed")
	ErrBusy        = errors.New("translate: operation already running")
	ErrEngine      = errors.New("translate: engine is unavailable")
)

type Language struct {
	Code string
	Name string
}

type Attribution struct {
	License   string
	SourceURL string
	ModelURL  string
}

type Asset struct {
	ID       string
	Kind     string
	Language string
	Bytes    int64
}

type Spec struct {
	ID          string
	Name        string
	Languages   []Language
	Attribution Attribution
}

func (s Spec) Language(code string) (Language, bool) {
	for _, lang := range s.Languages {
		if lang.Code == code {
			return lang, true
		}
	}
	return Language{}, false
}

type Progress struct {
	Downloaded int64 `json:"downloaded"`
	Total      int64 `json:"total"`
}

type Plan struct {
	Missing []Asset
	Bytes   int64
}

type Engine interface {
	Translate(ctx context.Context, text string) (string, error)
	Close() error
}

type Adapter interface {
	Spec() Spec
	Supports(from, to string) bool
	Plan(from, to string) (Plan, error)
	Install(ctx context.Context, from, to string, progress func(Progress)) error
	InstallAsset(ctx context.Context, id string, progress func(Progress)) error
	NewEngine(from, to string) (Engine, error)
	DeleteAll() error
}

type Factory interface {
	Spec() Spec
	Supports(from, to string) bool
	Open(dataDir string) (Adapter, error)
}
