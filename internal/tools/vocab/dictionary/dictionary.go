package dictionary

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"unicode"
)

// ErrNotFound means the adapter answered normally but has no entry for the
// requested term.
var ErrNotFound = errors.New("dictionary: word not found")

// Definition is one meaning of a term, optionally with a part of speech.
type Definition struct {
	PartOfSpeech string
	Meaning      string
}

// Result is the cleaned lookup result shown to the user before saving.
type Result struct {
	Term        string
	Phonetic    string
	AudioURL    string
	Definitions []Definition
	Examples    []string
}

// Built-in dictionary languages use BCP 47 tags.
const (
	LanguageEnglish = "en"
	LanguageChinese = "zh-Hans"
)

// Adapter is a dictionary source.
type Adapter interface {
	ID() string
	Name() string
	SourceLanguage() string
	TargetLanguage() string
	Supports(fromLang, toLang string) bool
	Lookup(ctx context.Context, term string) (Result, error)
	SourceURL(term string) string
}

const (
	maxDefinitions = 50
	maxExamples    = 50
)

func normalizeResult(term string, r Result) Result {
	out := Result{
		Term:        strings.TrimSpace(term),
		Phonetic:    strings.TrimSpace(r.Phonetic),
		AudioURL:    normalizeAudioURL(r.AudioURL),
		Definitions: make([]Definition, 0, len(r.Definitions)),
		Examples:    make([]string, 0, len(r.Examples)),
	}
	seenDefs := make(map[string]bool)
	for _, d := range r.Definitions {
		part := strings.TrimSpace(d.PartOfSpeech)
		meaning := strings.TrimSpace(d.Meaning)
		if meaning == "" {
			continue
		}
		key := part + "\x00" + meaning
		if seenDefs[key] {
			continue
		}
		seenDefs[key] = true
		out.Definitions = append(out.Definitions, Definition{PartOfSpeech: part, Meaning: meaning})
		if len(out.Definitions) == maxDefinitions {
			break
		}
	}
	seenExamples := make(map[string]bool)
	for _, example := range r.Examples {
		example = strings.TrimSpace(example)
		if example == "" || seenExamples[example] {
			continue
		}
		seenExamples[example] = true
		out.Examples = append(out.Examples, example)
		if len(out.Examples) == maxExamples {
			break
		}
	}
	if out.AudioURL == "" {
		out.AudioURL = FallbackSpeechURL(out.Term)
	}
	return out
}

const (
	chineseSpeechLanguage = "zh-CN"
	englishSpeechLanguage = "en-US"
)

func speechURL(lang, text string) string {
	u := url.URL{Scheme: "speech", Host: lang, Path: "/" + text}
	return u.String()
}

// FallbackSpeechURL returns a system speech URL for terms without remote audio.
func FallbackSpeechURL(term string) string {
	term = strings.TrimSpace(term)
	if term == "" {
		return ""
	}
	if hasHan(term) {
		return speechURL(chineseSpeechLanguage, term)
	}
	return speechURL(englishSpeechLanguage, term)
}

func normalizeAudioURL(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "//") {
		return "https:" + s
	}
	return s
}

// DetectLanguage returns the language tag of a term when it is apparent from the script.
func DetectLanguage(term string) string {
	if hasHan(term) {
		return LanguageChinese
	}
	if hasLatin(term) {
		return LanguageEnglish
	}
	return ""
}

func hasHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func hasLatin(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Latin, r) {
			return true
		}
	}
	return false
}
