package vocab

import (
	"strings"
	"time"
	"unicode/utf8"

	"my-tools/internal/tools/vocab/dictionary"
	"my-tools/locales"
)

type messageError struct {
	message func() string
}

func (e *messageError) Error() string {
	return e.message()
}

var (
	ErrTermExists     = &messageError{locales.VocabErrTermExists}
	ErrNotFound       = &messageError{locales.VocabErrNotFound}
	ErrEmptyTerm      = &messageError{locales.VocabErrEmptyTerm}
	ErrTermTooLong    = &messageError{locales.VocabErrTermTooLong}
	ErrNoDefinitions  = &messageError{locales.VocabErrNoDefinitions}
	ErrInvalidEntry   = &messageError{locales.VocabErrInvalidEntry}
	ErrPreviewMissing = &messageError{locales.VocabErrPreviewMissing}
	ErrNoChanges      = &messageError{locales.VocabErrNoChanges}
)

const maxTermRunes = 200

// Definition is re-exported for callers such as views that should not
// import the dictionary package directly.
type Definition = dictionary.Definition

// Entry is a confirmed dictionary snapshot stored in SQLite.
type Entry struct {
	ID          int64
	Term        string
	Phonetic    string
	AudioURL    string
	Definitions []dictionary.Definition
	Examples    []string
	AdapterID   string
	LookedUpAt  time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// PreviewStatus describes the current lookup state.
type PreviewStatus string

const (
	PreviewIdle     PreviewStatus = "idle"
	PreviewQuerying PreviewStatus = "querying"
	PreviewSuccess  PreviewStatus = "success"
	PreviewNotFound PreviewStatus = "notfound"
	PreviewError    PreviewStatus = "error"
)

// AdapterOption is the non-UI metadata shown in the adapter selector.
type AdapterOption struct {
	ID   string
	Name string
}

// State is the immutable snapshot read by the interface.
type State struct {
	Entries    []Entry
	AllEntries []Entry
	Query      string
	Date       string
	Dates      []string

	SelectedID int64
	Term       string
	AdapterID  string

	Adapters []AdapterOption

	PreviewStatus      PreviewStatus
	Preview            dictionary.Result
	PreviewAdapterID   string
	PreviewAdapterName string
	PreviewError       string

	Message    string
	CanSave    bool
	CanDelete  bool
	CanRequery bool
}

func normalizeTerm(raw string) (string, error) {
	term := strings.TrimSpace(raw)
	if term == "" {
		return "", ErrEmptyTerm
	}
	if utf8.RuneCountInString(term) > maxTermRunes {
		return "", ErrTermTooLong
	}
	return term, nil
}

func sanitizeEntry(e Entry) (Entry, error) {
	term, err := normalizeTerm(e.Term)
	if err != nil {
		return Entry{}, err
	}
	e.Term = term
	e.Phonetic = strings.TrimSpace(e.Phonetic)
	e.AudioURL = strings.TrimSpace(e.AudioURL)
	e.AdapterID = strings.TrimSpace(e.AdapterID)
	if e.AdapterID == "" {
		return Entry{}, ErrInvalidEntry
	}
	seen := make(map[string]bool)
	defs := make([]dictionary.Definition, 0, len(e.Definitions))
	for _, d := range e.Definitions {
		part := strings.TrimSpace(d.PartOfSpeech)
		meaning := strings.TrimSpace(d.Meaning)
		if meaning == "" {
			continue
		}
		key := part + "\x00" + meaning
		if seen[key] {
			continue
		}
		seen[key] = true
		defs = append(defs, dictionary.Definition{PartOfSpeech: part, Meaning: meaning})
	}
	if len(defs) == 0 {
		return Entry{}, ErrNoDefinitions
	}
	e.Definitions = defs
	seenExample := make(map[string]bool)
	examples := make([]string, 0, len(e.Examples))
	for _, ex := range e.Examples {
		ex = strings.TrimSpace(ex)
		if ex == "" || seenExample[ex] {
			continue
		}
		seenExample[ex] = true
		examples = append(examples, ex)
	}
	e.Examples = examples
	return e, nil
}

// FallbackSpeechURL returns a system speech URL for terms without remote audio.
func FallbackSpeechURL(term string) string {
	return dictionary.FallbackSpeechURL(term)
}

func cloneEntry(e Entry) Entry {
	e.Definitions = append([]dictionary.Definition(nil), e.Definitions...)
	e.Examples = append([]string(nil), e.Examples...)
	return e
}

func cloneResult(r dictionary.Result) dictionary.Result {
	r.Definitions = append([]dictionary.Definition(nil), r.Definitions...)
	r.Examples = append([]string(nil), r.Examples...)
	return r
}

func resultFromEntry(e Entry) dictionary.Result {
	return dictionary.Result{
		Term:        e.Term,
		Phonetic:    e.Phonetic,
		AudioURL:    e.AudioURL,
		Definitions: append([]dictionary.Definition(nil), e.Definitions...),
		Examples:    append([]string(nil), e.Examples...),
	}
}

func cloneState(s State) State {
	entries := make([]Entry, len(s.Entries))
	for i := range s.Entries {
		entries[i] = cloneEntry(s.Entries[i])
	}
	s.Entries = entries
	all := make([]Entry, len(s.AllEntries))
	for i := range s.AllEntries {
		all[i] = cloneEntry(s.AllEntries[i])
	}
	s.AllEntries = all
	s.Dates = append([]string(nil), s.Dates...)
	s.Adapters = append([]AdapterOption(nil), s.Adapters...)
	s.Preview = cloneResult(s.Preview)
	return s
}

func definitionsEqual(a, b []dictionary.Definition) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if strings.TrimSpace(a[i].PartOfSpeech) != strings.TrimSpace(b[i].PartOfSpeech) ||
			strings.TrimSpace(a[i].Meaning) != strings.TrimSpace(b[i].Meaning) {
			return false
		}
	}
	return true
}

func stringsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if strings.TrimSpace(a[i]) != strings.TrimSpace(b[i]) {
			return false
		}
	}
	return true
}

func resultMatchesEntry(r dictionary.Result, adapterID string, e Entry, term string) bool {
	return strings.TrimSpace(r.Term) == term &&
		strings.TrimSpace(r.Phonetic) == strings.TrimSpace(e.Phonetic) &&
		strings.TrimSpace(r.AudioURL) == strings.TrimSpace(e.AudioURL) &&
		adapterID == e.AdapterID &&
		definitionsEqual(r.Definitions, e.Definitions) &&
		stringsEqual(r.Examples, e.Examples)
}
