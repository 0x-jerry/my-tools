package dictionary

import "testing"

func TestFallbackSpeechURL(t *testing.T) {
	cases := map[string]string{
		"record":     "speech://en-US/record",
		"ice cream":  "speech://en-US/ice%20cream",
		"酆":          "speech://zh-CN/%E9%85%86",
		"  record  ": "speech://en-US/record",
		"":           "",
	}
	for term, want := range cases {
		if got := FallbackSpeechURL(term); got != want {
			t.Errorf("FallbackSpeechURL(%q) = %q, want %q", term, got, want)
		}
	}
}
