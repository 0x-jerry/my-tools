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
}

// Assembler turns commit and replace events into final text.
type Assembler struct {
	words []Word
}

// Apply merges events into the accumulated text.
func (a *Assembler) Apply(events []Event) {
	for _, ev := range events {
		switch ev.Type {
		case "commit":
			a.words = append(a.words, ev.Words...)
		case "replace":
			a.words = append([]Word(nil), ev.Words...)
		}
	}
}

// Text renders the final transcript using the upstream join rules.
func (a *Assembler) Text() string {
	var b strings.Builder
	for _, w := range a.words {
		if w.Text == "\n" || w.Text == "\n\n" {
			b.WriteString(w.Text)
			continue
		}
		if b.Len() > 0 && !w.Join {
			b.WriteByte(' ')
		}
		b.WriteString(w.Text)
	}
	return strings.TrimSpace(b.String())
}
