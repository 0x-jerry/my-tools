package views

import "testing"

func TestLanguageNamesFollowLocale(t *testing.T) {
	ui := New()
	if got := ui.LanguageName("zh-Hans", "zh"); got != "中文（普通话）" {
		t.Fatalf("zh name = %q", got)
	}
	if got := ui.LanguageName("en", "zh"); got != "Chinese (Mandarin)" {
		t.Fatalf("en name = %q", got)
	}
	if got := ui.LanguageName("en", "xx"); got != "xx" {
		t.Fatalf("fallback = %q", got)
	}
}
