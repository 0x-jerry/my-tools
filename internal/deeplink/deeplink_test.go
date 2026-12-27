package deeplink

import "testing"

func TestParseVocabAdd(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		word string
		ok   bool
	}{
		{name: "word", raw: "mytools://tool/vocab?action=add&word=apple", word: "apple", ok: true},
		{name: "trimmed", raw: "mytools://tool/vocab?action=add&word=%20banana%20", word: "banana", ok: true},
		{name: "chinese", raw: "mytools://tool/vocab?action=add&word=%E8%8B%B9%E6%9E%9C", word: "苹果", ok: true},
		{name: "encoded plus", raw: "mytools://tool/vocab?action=add&word=C%2B%2B", word: "C++", ok: true},
		{name: "extra param", raw: "mytools://tool/vocab?action=add&word=apple&source=test", word: "apple", ok: true},
		{name: "uppercase scheme and host", raw: "MYTOOLS://TOOL/vocab?action=add&word=apple", word: "apple", ok: true},
		{name: "empty word", raw: "mytools://tool/vocab?action=add&word=%20"},
		{name: "missing word", raw: "mytools://tool/vocab?action=add"},
		{name: "missing action", raw: "mytools://tool/vocab?word=apple"},
		{name: "wrong action", raw: "mytools://tool/vocab?action=save&word=apple"},
		{name: "wrong scheme", raw: "mytool://tool/vocab?action=add&word=apple"},
		{name: "wrong host", raw: "mytools://other/vocab?action=add&word=apple"},
		{name: "wrong path", raw: "mytools://tool/vocab/extra?action=add&word=apple"},
		{name: "port", raw: "mytools://tool:80/vocab?action=add&word=apple"},
		{name: "userinfo", raw: "mytools://user@tool/vocab?action=add&word=apple"},
		{name: "malformed query", raw: "mytools://tool/vocab?action=add&word=%zz"},
		{name: "opaque", raw: "mytools:tool/vocab?action=add&word=apple"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			word, ok := ParseVocabAdd(tt.raw)
			if ok != tt.ok || word != tt.word {
				t.Fatalf("ParseVocabAdd(%q) = %q, %v; want %q, %v", tt.raw, word, ok, tt.word, tt.ok)
			}
		})
	}
}

func TestVocabAddURLRoundTrip(t *testing.T) {
	for _, word := range []string{"apple", "苹果", "C++", "two words"} {
		got, ok := ParseVocabAdd(VocabAddURL(word))
		if !ok || got != word {
			t.Fatalf("round trip %q = %q, %v", word, got, ok)
		}
	}
}
