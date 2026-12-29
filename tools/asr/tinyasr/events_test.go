package tinyasr

import "testing"

func TestAssemblerJoinsCommitReplaceAndIgnoresPartial(t *testing.T) {
	var a Assembler
	a.Apply([]Event{
		{Type: "partial", Words: []Word{{Text: "wrong"}}},
		{Type: "commit", Words: []Word{{Text: "Hello,"}, {Text: "world"}}},
		{Type: "eou", Words: []Word{{Text: "eou"}}},
		{Type: "commit", Words: []Word{{Text: "你"}, {Text: "好", Join: true}, {Text: "\n"}, {Text: "abc", Join: true}}},
	})
	if got := a.Text(); got != "Hello, world 你好\nabc" {
		t.Fatalf("text = %q", got)
	}
	a.Apply([]Event{{Type: "replace", Words: []Word{{Text: "Replaced"}, {Text: "text"}}}})
	if got := a.Text(); got != "Replaced text" {
		t.Fatalf("replace text = %q", got)
	}
}

func TestAssemblerTrimsAndHandlesEmpty(t *testing.T) {
	var a Assembler
	if a.Text() != "" {
		t.Fatal("empty assembler has text")
	}
	a.Apply([]Event{{Type: "commit", Words: []Word{{Text: " "}, {Text: "word"}}}})
	if got := a.Text(); got != "word" {
		t.Fatalf("trimmed text = %q", got)
	}
}
