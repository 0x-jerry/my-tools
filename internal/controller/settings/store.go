package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const fileName = "settings.json"

// Store reads and writes settings.json in one user data directory.
type Store struct {
	path string
}

func NewStore(dir string) *Store {
	if dir == "" {
		return &Store{}
	}
	return &Store{path: filepath.Join(dir, fileName)}
}

func (s *Store) Load() (Preferences, error) {
	if s == nil || s.path == "" {
		return DefaultPreferences(), errors.New("settings directory is unavailable")
	}
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return DefaultPreferences(), nil
	}
	if err != nil {
		return DefaultPreferences(), fmt.Errorf("read settings: %w", err)
	}
	p, err := ParsePreferences(data)
	if err != nil {
		return DefaultPreferences(), err
	}
	return p, nil
}

// ParsePreferences decodes and validates persisted settings data.
func ParsePreferences(data []byte) (Preferences, error) {
	var p Preferences
	if err := json.Unmarshal(data, &p); err != nil {
		return DefaultPreferences(), fmt.Errorf("decode settings: %w", err)
	}
	migrateLegacyVocab(data, &p)
	return normalizePreferences(p)
}

// MarshalPreferences validates and encodes settings data.
func MarshalPreferences(p Preferences) ([]byte, error) {
	normalized, err := normalizePreferences(p)
	if err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(normalized, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode settings: %w", err)
	}
	return append(data, '\n'), nil
}

// ValidatePreferences checks persisted settings data without saving it.
func ValidatePreferences(data []byte) error {
	_, err := ParsePreferences(data)
	return err
}

func migrateLegacyVocab(data []byte, p *Preferences) {
	if _, ok := p.ToolSettings["vocab"]; ok {
		return
	}
	var raw map[string]json.RawMessage
	if json.Unmarshal(data, &raw) != nil {
		return
	}
	var legacy struct {
		TargetLanguage string   `json:"vocabTargetLanguage"`
		Dictionaries   []string `json:"vocabDictionaries"`
	}
	if json.Unmarshal(data, &legacy) != nil {
		return
	}
	settings := map[string]any{}
	if legacy.TargetLanguage != "" {
		settings["targetLanguage"] = legacy.TargetLanguage
	}
	if legacy.Dictionaries != nil {
		settings["dictionaries"] = legacy.Dictionaries
	}
	if len(settings) == 0 {
		return
	}
	encoded, err := json.Marshal(settings)
	if err != nil {
		return
	}
	if p.ToolSettings == nil {
		p.ToolSettings = map[string]json.RawMessage{}
	}
	p.ToolSettings["vocab"] = encoded
}

func (s *Store) Save(p Preferences) error {
	if s == nil || s.path == "" {
		return errors.New("settings directory is unavailable")
	}
	data, err := MarshalPreferences(p)
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create settings directory: %w", err)
	}
	tmp, err := os.CreateTemp(dir, fileName+".*.tmp")
	if err != nil {
		return fmt.Errorf("create settings file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := tmp.Write(data); err != nil {
		cleanup()
		return fmt.Errorf("write settings: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("close settings: %w", err)
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("chmod settings: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("replace settings: %w", err)
	}
	return nil
}
