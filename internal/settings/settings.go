package settings

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Theme selects the app's appearance.
type Theme string

const (
	ThemeSystem Theme = "system"
	ThemeLight  Theme = "light"
	ThemeDark   Theme = "dark"

	legacyThemeBeige Theme = "beige"
)

// LightTheme selects the palette used when the app appears light.
type LightTheme string

const (
	LightThemeStandard LightTheme = "light"
	LightThemeBeige    LightTheme = "beige"
)

// DarkTheme selects the palette used when the app appears dark.
type DarkTheme string

const (
	DarkThemeStandard DarkTheme = "dark"
)

// Language selects the interface language.
type Language string

const (
	LanguageSystem  Language = "system"
	LanguageChinese Language = "zh-Hans"
	LanguageEnglish Language = "en"
)

// VocabTargetLanguage selects the language of vocabulary lookups.
type VocabTargetLanguage string

const (
	VocabTargetLanguageSystem  VocabTargetLanguage = "system"
	VocabTargetLanguageEnglish VocabTargetLanguage = "en"
	VocabTargetLanguageChinese VocabTargetLanguage = "zh-Hans"
)

// Built-in vocabulary dictionary IDs shared with the vocabulary tool.
const (
	VocabDictionaryFreeDictionary = "freedict-en"
	VocabDictionaryHwxnet         = "wiktionary-zh"
)

// AccentColor is an optional custom accent color as #RRGGBB.
type AccentColor string

var (
	ErrInvalidTheme      = errors.New("settings: invalid theme")
	ErrInvalidLightTheme = errors.New("settings: invalid light theme")
	ErrInvalidDarkTheme  = errors.New("settings: invalid dark theme")
	ErrInvalidAccent     = errors.New("settings: invalid accent color")
	ErrInvalidLanguage   = errors.New("settings: invalid language")

	ErrInvalidVocabTargetLanguage = errors.New("settings: invalid vocabulary target language")
	ErrInvalidVocabDictionaries   = errors.New("settings: invalid vocabulary dictionaries")
)

const (
	DefaultFontSize = 14
	MinFontSize     = 12
	MaxFontSize     = 18
)

// UpdateFrequency selects how often the app checks for updates in the background.
type UpdateFrequency string

const (
	UpdateFrequencyDaily   UpdateFrequency = "daily"
	UpdateFrequencyWeekly  UpdateFrequency = "weekly"
	UpdateFrequencyMonthly UpdateFrequency = "monthly"
)

var (
	ErrInvalidFont            = errors.New("settings: invalid font")
	ErrInvalidFontSize        = errors.New("settings: invalid font size")
	ErrInvalidUpdateFrequency = errors.New("settings: invalid update frequency")
)

// Preferences are the settings saved between launches.
type Preferences struct {
	Theme           Theme           `json:"theme"`
	LightTheme      LightTheme      `json:"lightTheme,omitempty"`
	DarkTheme       DarkTheme       `json:"darkTheme,omitempty"`
	Accent          AccentColor     `json:"accent,omitempty"`
	Font            string          `json:"font,omitempty"`
	FontSize        int             `json:"fontSize,omitempty"`
	UpdateFrequency UpdateFrequency `json:"updateFrequency,omitempty"`
	Language        Language        `json:"language,omitempty"`

	VocabTargetLanguage VocabTargetLanguage `json:"vocabTargetLanguage,omitempty"`
	VocabDictionaries   []string            `json:"vocabDictionaries"`
}

func DefaultPreferences() Preferences {
	return Preferences{
		Theme:           ThemeSystem,
		LightTheme:      LightThemeStandard,
		DarkTheme:       DarkThemeStandard,
		FontSize:        DefaultFontSize,
		UpdateFrequency: UpdateFrequencyDaily,
		Language:        LanguageSystem,

		VocabTargetLanguage: VocabTargetLanguageSystem,
		VocabDictionaries:   defaultVocabDictionaries(),
	}
}

func defaultVocabDictionaries() []string {
	return []string{VocabDictionaryFreeDictionary, VocabDictionaryHwxnet}
}

func (l Language) valid() bool {
	return l == LanguageSystem || l == LanguageChinese || l == LanguageEnglish
}

func (l VocabTargetLanguage) valid() bool {
	return l == VocabTargetLanguageSystem || l == VocabTargetLanguageEnglish || l == VocabTargetLanguageChinese
}

func normalizeVocabDictionaries(ids []string) ([]string, bool) {
	out := make([]string, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if !validVocabDictionary(id) {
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

func validVocabDictionary(id string) bool {
	return id == VocabDictionaryFreeDictionary || id == VocabDictionaryHwxnet
}

func (t Theme) valid() bool {
	return t == ThemeSystem || t == ThemeLight || t == ThemeDark
}

func (t LightTheme) valid() bool {
	return t == LightThemeStandard || t == LightThemeBeige
}

func (t DarkTheme) valid() bool {
	return t == DarkThemeStandard
}

func (c AccentColor) valid() bool {
	if c == "" {
		return true
	}
	if len(c) != 7 || c[0] != '#' {
		return false
	}
	for i := 1; i < len(c); i++ {
		d := c[i]
		if !('0' <= d && d <= '9' || 'A' <= d && d <= 'F' || 'a' <= d && d <= 'f') {
			return false
		}
	}
	return true
}

func validFontFamily(font string) bool {
	return !strings.ContainsAny(font, "\r\n\t")
}

func validFontSize(size int) bool {
	return size >= MinFontSize && size <= MaxFontSize
}

func (f UpdateFrequency) valid() bool {
	return f == UpdateFrequencyDaily || f == UpdateFrequencyWeekly || f == UpdateFrequencyMonthly
}

// Duration returns the background check interval for the frequency.
func (f UpdateFrequency) Duration() time.Duration {
	switch f {
	case UpdateFrequencyWeekly:
		return 7 * 24 * time.Hour
	case UpdateFrequencyMonthly:
		return 30 * 24 * time.Hour
	default:
		return 24 * time.Hour
	}
}

func normalizePreferences(p Preferences) (Preferences, error) {
	if p.Theme == "" {
		p.Theme = ThemeSystem
	}
	if p.Theme == legacyThemeBeige {
		p.Theme = ThemeLight
		if p.LightTheme == "" {
			p.LightTheme = LightThemeBeige
		}
	}
	if !p.Theme.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown theme %q", p.Theme)
	}
	if p.LightTheme == "" {
		p.LightTheme = LightThemeStandard
	}
	if !p.LightTheme.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown light theme %q", p.LightTheme)
	}
	if p.DarkTheme == "" {
		p.DarkTheme = DarkThemeStandard
	}
	if !p.DarkTheme.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown dark theme %q", p.DarkTheme)
	}
	if !p.Accent.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown accent color %q", p.Accent)
	}
	p.Accent = AccentColor(strings.ToUpper(string(p.Accent)))
	p.Font = strings.TrimSpace(p.Font)
	if !validFontFamily(p.Font) {
		return DefaultPreferences(), fmt.Errorf("invalid font %q", p.Font)
	}
	if p.FontSize == 0 {
		p.FontSize = DefaultFontSize
	}
	if !validFontSize(p.FontSize) {
		return DefaultPreferences(), fmt.Errorf("unknown font size %d", p.FontSize)
	}
	if p.UpdateFrequency == "" {
		p.UpdateFrequency = UpdateFrequencyDaily
	}
	if !p.UpdateFrequency.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown update frequency %q", p.UpdateFrequency)
	}
	if p.Language == "" {
		p.Language = LanguageSystem
	}
	if !p.Language.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown language %q", p.Language)
	}
	if p.VocabTargetLanguage == "" {
		p.VocabTargetLanguage = VocabTargetLanguageSystem
	}
	if !p.VocabTargetLanguage.valid() {
		return DefaultPreferences(), fmt.Errorf("unknown vocabulary target language %q", p.VocabTargetLanguage)
	}
	if p.VocabDictionaries == nil {
		p.VocabDictionaries = defaultVocabDictionaries()
	} else {
		ids, ok := normalizeVocabDictionaries(p.VocabDictionaries)
		if !ok {
			return DefaultPreferences(), fmt.Errorf("unknown vocabulary dictionary in %v", p.VocabDictionaries)
		}
		p.VocabDictionaries = ids
	}
	return p, nil
}
