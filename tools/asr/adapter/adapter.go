package adapter

import (
	"context"
	"errors"
)

var (
	ErrBusy                  = errors.New("asr: operation already running")
	ErrLanguage              = errors.New("asr: unsupported language")
	ErrIncomplete            = errors.New("asr: component is not installed")
	ErrNoEngine              = errors.New("asr: engine is not loaded")
	ErrLanguageIDUnsupported = errors.New("asr: language identification is unsupported")
)

type AssetKind string

const (
	AssetEngine AssetKind = "engine"
	AssetModel  AssetKind = "model"
)

type Asset struct {
	ID       string
	Kind     AssetKind
	Language string
}

type Language struct {
	Code       string
	DetectCode string
}

type UI interface {
	LanguageName(locale, code string) string
}

type Attribution struct {
	LicenseName    string
	SourceURL      string
	ModelSourceURL string
}

type Spec struct {
	ID                 string
	Name               string
	Languages          []Language
	Assets             []Asset
	SupportsLanguageID bool
	Attribution        Attribution
}

func (s Spec) Language(code string) (Language, bool) {
	for _, lang := range s.Languages {
		if lang.Code == code {
			return lang, true
		}
	}
	return Language{}, false
}

func (s Spec) LanguageCodes() []string {
	out := make([]string, 0, len(s.Languages))
	for _, lang := range s.Languages {
		out = append(out, lang.Code)
	}
	return out
}

type Progress struct {
	Downloaded int64 `json:"downloaded"`
	Total      int64 `json:"total"`
}

type Session interface {
	Push(samples []int16) error
	LiveText() string
	Finish() (string, error)
	Close() error
}

type Engine interface {
	Load(language string) error
	LoadLanguageID() error
	UnloadLanguageID()
	DetectLanguage(samples []int16, candidates []string) (string, error)
	Start() (Session, error)
	Close() error
}

type Adapter interface {
	Spec() Spec
	UI() UI
	AssetInstalled(id string) bool
	InstallAsset(ctx context.Context, id string, progress func(Progress)) error
	DeleteAsset(id string) error
	NewEngine() Engine
}

type Factory interface {
	Spec() Spec
	Open(dataDir string) (Adapter, error)
}
