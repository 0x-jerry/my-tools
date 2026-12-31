package main

import (
	"strings"
	"testing"
)

func TestRedactedLinkDropsQueryAndFragment(t *testing.T) {
	raw := "mytools://tool/translate?action=translate&text=secret%20text#fragment"
	got := redactedLink(raw)
	if got != "mytools://tool/translate" || strings.Contains(got, "secret") || strings.Contains(got, "?") {
		t.Fatalf("redacted = %q", got)
	}
	if got := redactedLink("::bad"); got != "invalid" {
		t.Fatalf("invalid = %q", got)
	}
}
