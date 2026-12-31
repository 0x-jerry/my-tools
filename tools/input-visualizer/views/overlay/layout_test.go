package overlay

import (
	"testing"

	"my-tools/tools/input-visualizer/input"
	"my-tools/tools/input-visualizer/presentation"
)

func textKey(text string) input.KeyLabel { return input.KeyLabel{Text: text} }

func TestKeyboardKeysKeepLatestTenUnits(t *testing.T) {
	var completed []presentation.CompletedGroup
	var keys []input.KeyLabel
	for _, ch := range "ABCDEFGHIJKL" {
		keys = append(keys, textKey(string(ch)))
	}
	completed = append(completed, presentation.CompletedGroup{Keys: keys[:11]})
	view := buildKeyboardKeys(presentation.KeyboardView{
		Completed: completed,
		Current:   []input.KeyLabel{keys[11]},
	})
	if len(view) != 10 {
		t.Fatalf("keys = %d, want 10", len(view))
	}
	if view[0].Label.Text != "C" || view[9].Label.Text != "L" {
		t.Fatalf("keys = %q..%q", view[0].Label.Text, view[9].Label.Text)
	}
	if view[0].Pressed || !view[9].Pressed {
		t.Fatalf("pressed flags = %v..%v", view[0].Pressed, view[9].Pressed)
	}
}

func TestKeyboardKeysCountWideKeysAsTwo(t *testing.T) {
	var completed []presentation.CompletedGroup
	for range 6 {
		completed = append(completed, presentation.CompletedGroup{
			Keys: []input.KeyLabel{{Special: input.SpecialSpace}},
		})
	}
	view := buildKeyboardKeys(presentation.KeyboardView{Completed: completed})
	if len(view) != 5 {
		t.Fatalf("spaces shown = %d, want 5", len(view))
	}
	mixed := buildKeyboardKeys(presentation.KeyboardView{
		Completed: []presentation.CompletedGroup{
			{Keys: []input.KeyLabel{textKey("1"), textKey("2"), textKey("3"), textKey("4"), textKey("5"), textKey("6"), textKey("7"), textKey("8")}},
			{Keys: []input.KeyLabel{{Special: input.SpecialSpace}, {Special: input.SpecialSpace}}},
		},
	})
	if len(mixed) != 8 {
		t.Fatalf("mixed keys = %d, want 8", len(mixed))
	}
	if mixed[0].Label.Text != "3" {
		t.Fatalf("mixed oldest = %q, want 3", mixed[0].Label.Text)
	}
}

func TestKeyboardKeysKeepInstanceIDs(t *testing.T) {
	completed := []presentation.CompletedGroup{{
		Keys: []input.KeyLabel{textKey("A"), textKey("B")},
		IDs:  []int{11, 12},
	}}
	view := buildKeyboardKeys(presentation.KeyboardView{
		Completed:  completed,
		Current:    []input.KeyLabel{textKey("C")},
		CurrentIDs: []int{13},
	})
	if len(view) != 3 || view[0].ID != 11 || view[1].ID != 12 || view[2].ID != 13 {
		t.Fatalf("key ids = %+v", view)
	}
}
