package dictionary

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"my-tools/locales"
)

// FreeDictionary implements the English adapter backed by
// api.dictionaryapi.dev.
type FreeDictionary struct {
	client  *http.Client
	baseURL string
}

// NewFreeDictionary returns the freedict-en adapter.
func NewFreeDictionary(client *http.Client) *FreeDictionary {
	if client == nil {
		client = http.DefaultClient
	}
	return &FreeDictionary{client: client, baseURL: "https://api.dictionaryapi.dev"}
}

func (a *FreeDictionary) ID() string             { return "freedict-en" }
func (a *FreeDictionary) Name() string           { return locales.DictFreeDictionary() }
func (a *FreeDictionary) SourceLanguage() string { return LanguageEnglish }
func (a *FreeDictionary) TargetLanguage() string { return LanguageEnglish }

func (a *FreeDictionary) Supports(fromLang, toLang string) bool {
	return fromLang == LanguageEnglish && toLang == LanguageEnglish
}

func (a *FreeDictionary) entryURL(term string) string {
	return strings.TrimRight(a.baseURL, "/") + "/api/v2/entries/en/" + url.PathEscape(term)
}

func (a *FreeDictionary) SourceURL(term string) string {
	term = strings.TrimSpace(term)
	if term == "" {
		return ""
	}
	return a.entryURL(term)
}

type freeEntry struct {
	Word      string `json:"word"`
	Phonetic  string `json:"phonetic"`
	Phonetics []struct {
		Text  string `json:"text"`
		Audio string `json:"audio"`
	} `json:"phonetics"`
	Meanings []struct {
		PartOfSpeech string `json:"partOfSpeech"`
		Definitions  []struct {
			Definition string `json:"definition"`
			Example    string `json:"example"`
		} `json:"definitions"`
	} `json:"meanings"`
}

func (a *FreeDictionary) Lookup(ctx context.Context, term string) (Result, error) {
	term = strings.TrimSpace(term)
	if term == "" {
		return Result{}, ErrNotFound
	}
	target := a.entryURL(term)
	body, err := fetch(ctx, a.client, target, "application/json")
	if err != nil {
		return Result{}, err
	}
	var entries []freeEntry
	if err := json.Unmarshal(body, &entries); err != nil {
		return Result{}, fmt.Errorf("freedict: decode response: %w", err)
	}
	if len(entries) == 0 {
		return Result{}, ErrNotFound
	}
	var result Result
	for _, entry := range entries {
		if result.Phonetic == "" && strings.TrimSpace(entry.Phonetic) != "" {
			result.Phonetic = entry.Phonetic
		}
		for _, p := range entry.Phonetics {
			if result.Phonetic == "" && strings.TrimSpace(p.Text) != "" {
				result.Phonetic = p.Text
			}
			if result.AudioURL == "" && strings.TrimSpace(p.Audio) != "" {
				result.AudioURL = p.Audio
			}
		}
		for _, meaning := range entry.Meanings {
			for _, d := range meaning.Definitions {
				result.Definitions = append(result.Definitions, Definition{
					PartOfSpeech: meaning.PartOfSpeech,
					Meaning:      d.Definition,
				})
				if strings.TrimSpace(d.Example) != "" {
					result.Examples = append(result.Examples, d.Example)
				}
			}
		}
	}
	result = normalizeResult(term, result)
	if len(result.Definitions) == 0 {
		return Result{}, ErrNotFound
	}
	return result, nil
}
