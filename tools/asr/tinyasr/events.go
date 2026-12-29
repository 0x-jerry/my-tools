package tinyasr

import "strings"

// Word is one decoded token with the model's joining hint.
type Word struct {
	Text string `json:"text"`
	Join bool   `json:"join"`
}

// Event is one entry returned by the tinyasr streaming API.
type Event struct {
	Type  string `json:"type"`
	Words []Word `json:"words"`
	Open  []Word `json:"open"`
	Tail  []Word `json:"tail"`
}

// Assembler turns commit, replace and partial events into text.
type Assembler struct {
	words   []Word
	partial []Word
}

// Apply merges events into the accumulated text.
func (a *Assembler) Apply(events []Event) {
	for _, ev := range events {
		switch ev.Type {
		case "commit":
			a.words = append(a.words, ev.Words...)
			a.partial = nil
		case "replace":
			a.words = append([]Word(nil), ev.Words...)
			a.partial = nil
		case "partial":
			a.partial = append(append([]Word(nil), ev.Open...), ev.Tail...)
		}
	}
}

func renderWords(b *strings.Builder, words []Word) {
	for _, w := range words {
		if w.Text == "\n" || w.Text == "\n\n" {
			b.WriteString(w.Text)
			continue
		}
		if b.Len() > 0 && !w.Join {
			b.WriteByte(' ')
		}
		b.WriteString(w.Text)
	}
}

// Text renders the final transcript using the upstream join rules.
func (a *Assembler) Text() string {
	var b strings.Builder
	renderWords(&b, a.words)
	return strings.TrimSpace(b.String())
}

// LiveText renders committed words plus the current partial hypothesis.
func (a *Assembler) LiveText() string {
	var b strings.Builder
	renderWords(&b, a.words)
	renderWords(&b, a.partial)
	return strings.TrimSpace(b.String())
}
