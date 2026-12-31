//go:build windows

package windows

import (
	"errors"
	"testing"
	"time"

	"my-tools/tools/selection-toolbar/selection/placement"
)

func TestNormalizeSelection(t *testing.T) {
	cases := map[string]string{
		"  plain text  ":       "plain text",
		"line one\r\nline two": "line one\nline two",
		"line one\rline two":   "line one\nline two",
		"nul\x00byte":          "nulbyte",
		"\r\n\t \r\n":          "",
		"":                     "",
		"keep  inner  spacing": "keep  inner  spacing",
		"trailing newline\r\n": "trailing newline",
	}
	for in, want := range cases {
		if got := normalizeSelection(in); got != want {
			t.Fatalf("normalizeSelection(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGateDropsRepeatsWithinWindow(t *testing.T) {
	var g gate
	now := time.Now()
	if !g.Allow("hello", now) {
		t.Fatal("the first text should pass")
	}
	if g.Allow("hello", now.Add(dedupeWindow/2)) {
		t.Fatal("the same text inside the window should be dropped")
	}
	if !g.Allow("hello", now.Add(dedupeWindow+time.Millisecond)) {
		t.Fatal("the same text after the window should pass again")
	}
}

func TestGateKeepsDifferentText(t *testing.T) {
	var g gate
	now := time.Now()
	if !g.Allow("one", now) {
		t.Fatal("first text should pass")
	}
	if !g.Allow("two", now.Add(10*time.Millisecond)) {
		t.Fatal("different text should pass at once")
	}
}

func TestGateRejectsEmpty(t *testing.T) {
	var g gate
	if g.Allow("", time.Now()) {
		t.Fatal("empty text should never pass")
	}
}

func TestFirstSelectionPrefersFirstTier(t *testing.T) {
	tiers := []selectionTier{
		{name: tierFocus, read: func() (captureResult, error) { return captureResult{}, errNoTextPattern }},
		{name: tierPoint, read: func() (captureResult, error) { return captureResult{text: "from point"}, nil }},
		{name: tierAccess, read: func() (captureResult, error) { return captureResult{text: "from msaa"}, nil }},
	}
	result, tier, err := firstSelection(tiers)
	if err != nil || result.text != "from point" || tier != tierPoint {
		t.Fatalf("got %q/%s/%v, want %q/%s", result.text, tier, err, "from point", tierPoint)
	}
}

func TestFirstSelectionSkipsEmptySuccess(t *testing.T) {
	tiers := []selectionTier{
		{name: tierFocus, read: func() (captureResult, error) { return captureResult{text: "   "}, nil }},
		{name: tierPoint, read: func() (captureResult, error) { return captureResult{text: "real"}, nil }},
	}
	result, tier, err := firstSelection(tiers)
	if err != nil || result.text != "real" || tier != tierPoint {
		t.Fatalf("got %q/%s/%v", result.text, tier, err)
	}
}

// A provider that is still building its tree reports no text pattern at all;
// the worker uses that to retry after a short pause.
func TestFirstSelectionReportsNoTextPattern(t *testing.T) {
	tiers := []selectionTier{
		{name: tierFocus, read: func() (captureResult, error) { return captureResult{}, errNoTextPattern }},
		{name: tierPoint, read: func() (captureResult, error) { return captureResult{}, errNoTextPattern }},
	}
	if _, _, err := firstSelection(tiers); err != errNoTextPattern {
		t.Fatalf("err = %v, want errNoTextPattern", err)
	}
}

func TestFirstSelectionReportsOtherErrors(t *testing.T) {
	boom := errors.New("boom")
	tiers := []selectionTier{
		{name: tierFocus, read: func() (captureResult, error) { return captureResult{}, errNoTextPattern }},
		{name: tierPoint, read: func() (captureResult, error) { return captureResult{}, boom }},
	}
	if _, _, err := firstSelection(tiers); err != boom {
		t.Fatalf("err = %v, want boom", err)
	}
}

func TestFirstSelectionWithNoTiers(t *testing.T) {
	if _, _, err := firstSelection(nil); err == nil {
		t.Fatal("no tiers should report an error")
	}
}

func TestSuppressWindow(t *testing.T) {
	suppressUntil.Store(0)
	defer suppressUntil.Store(0)

	if suppressed(time.Now()) {
		t.Fatal("nothing is suppressed to begin with")
	}
	suppressFor(50 * time.Millisecond)
	if !suppressed(time.Now()) {
		t.Fatal("a fresh suppression should hold")
	}
	time.Sleep(60 * time.Millisecond)
	if suppressed(time.Now()) {
		t.Fatal("the suppression should have expired")
	}
}

// A shorter suppression must not shorten a longer one already in place.
func TestSuppressKeepsTheLaterDeadline(t *testing.T) {
	suppressUntil.Store(0)
	defer suppressUntil.Store(0)

	suppressFor(time.Second)
	suppressFor(time.Millisecond)
	if !suppressed(time.Now().Add(500 * time.Millisecond)) {
		t.Fatal("a shorter suppression overwrote the longer one")
	}
}

func TestMissBounds(t *testing.T) {
	if _, ok := missBounds(captureRequest{}); ok {
		t.Fatal("request without a point should have no bounds")
	}
	p := point{100, 200}
	bounds, ok := missBounds(captureRequest{hasPoint: true, point: p})
	if !ok || bounds != (placement.Rect{X: 100, Y: 200}) {
		t.Fatalf("click miss bounds = %+v/%v", bounds, ok)
	}
	bounds, ok = missBounds(captureRequest{
		hasPoint: true, point: point{300, 400},
		hasStart: true, start: point{100, 200},
	})
	if !ok || bounds != (placement.Rect{X: 100, Y: 200, Width: 200, Height: 200}) {
		t.Fatalf("drag miss bounds = %+v/%v", bounds, ok)
	}
}
