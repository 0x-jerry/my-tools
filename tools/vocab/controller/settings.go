package controller

import (
	"bytes"
	"encoding/json"

	"my-tools/internal/tool"
	"my-tools/tools/vocab/locales"
)

// TargetLanguage selects the preferred language of vocabulary lookups.
type TargetLanguage string

const ToolID = "vocab"

const (
	TargetLanguageSystem  TargetLanguage = "system"
	TargetLanguageEnglish TargetLanguage = "en"
	TargetLanguageChinese TargetLanguage = "zh-Hans"
)

// Built-in vocabulary dictionary IDs.
const (
	DictionaryCambridge = "cambridge-en-zh"
	DictionaryHwxnet    = "wiktionary-zh"
)

var (
	ErrInvalidTargetLanguage = &messageError{locales.VocabSettingsErrorInvalidTargetLanguage}
	ErrInvalidDictionaries   = &messageError{locales.VocabSettingsErrorInvalidDictionaries}
	ErrInvalidPageSize       = &messageError{locales.VocabSettingsErrorInvalidPageSize}
)

type Settings struct {
	TargetLanguage TargetLanguage `json:"targetLanguage"`
	Dictionaries   []string       `json:"dictionaries"`
	PageSize       int            `json:"pageSize"`
}

type SettingsModel struct{}

func DefaultSettings() Settings {
	return Settings{
		TargetLanguage: TargetLanguageSystem,
		Dictionaries:   []string{DictionaryCambridge, DictionaryHwxnet},
		PageSize:       defaultPageSize,
	}
}

func (SettingsModel) Defaults() json.RawMessage {
	raw, _ := json.Marshal(DefaultSettings())
	return raw
}

func SettingsCodecFor(model SettingsModel) tool.SettingsCodec[Settings] {
	return tool.SettingsCodec[Settings]{
		ID:        ToolID,
		Defaults:  DefaultSettings,
		Parse:     ParseSettings,
		Normalize: model.Normalize,
	}
}

func SettingsCodec() tool.SettingsCodec[Settings] { return SettingsCodecFor(SettingsModel{}) }

func (SettingsModel) Normalize(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return SettingsModel{}.Defaults(), nil
	}
	var settings Settings
	if err := json.Unmarshal(raw, &settings); err != nil {
		return nil, err
	}
	normalized, err := normalizeSettings(settings)
	if err != nil {
		return nil, err
	}
	return json.Marshal(normalized)
}

func ParseSettings(raw json.RawMessage) (Settings, error) {
	normalized, err := SettingsModel{}.Normalize(raw)
	if err != nil {
		return Settings{}, err
	}
	var settings Settings
	if err := json.Unmarshal(normalized, &settings); err != nil {
		return Settings{}, err
	}
	return settings, nil
}

func normalizeSettings(settings Settings) (Settings, error) {
	if settings.TargetLanguage == "" {
		settings.TargetLanguage = TargetLanguageSystem
	}
	if !validTargetLanguage(settings.TargetLanguage) {
		return Settings{}, ErrInvalidTargetLanguage
	}
	if settings.Dictionaries == nil {
		settings.Dictionaries = DefaultSettings().Dictionaries
	} else {
		ids, ok := normalizeDictionaries(settings.Dictionaries)
		if !ok {
			return Settings{}, ErrInvalidDictionaries
		}
		settings.Dictionaries = ids
	}
	if settings.PageSize == 0 {
		settings.PageSize = defaultPageSize
	} else if !validPageSize(settings.PageSize) {
		return Settings{}, ErrInvalidPageSize
	}
	return settings, nil
}

func validPageSize(size int) bool {
	switch size {
	case 10, 20, 50:
		return true
	}
	return false
}

func validTargetLanguage(language TargetLanguage) bool {
	return language == TargetLanguageSystem || language == TargetLanguageEnglish || language == TargetLanguageChinese
}

func normalizeDictionaries(ids []string) ([]string, bool) {
	out := make([]string, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if !validDictionary(id) {
			return nil, false
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out, true
}

func validDictionary(id string) bool {
	return id == DictionaryCambridge || id == DictionaryHwxnet
}
