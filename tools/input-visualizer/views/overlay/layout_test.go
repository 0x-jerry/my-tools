package overlay

import (
	"testing"

	"my-tools/internal/components/inputvisual"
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

func TestMouseStateTracksPressedButtonsAndScroll(t *testing.T) {
	snap := presentation.Snapshot{Effects: []presentation.MouseEffect{
		{Button: input.ButtonLeft, Pressed: true},
		{Button: input.ButtonRight, Pressed: false},
	}}
	state := buildMouseState(snap)
	if state == nil || !state.Left || state.Right || state.Middle || state.Scrolling {
		t.Fatalf("pressed state = %+v", state)
	}
	released := buildMouseState(presentation.Snapshot{Effects: []presentation.MouseEffect{
		{Button: input.ButtonLeft, Pressed: false},
	}})
	if released == nil || released.Left {
		t.Fatalf("released state = %+v", released)
	}
	scrolling := buildMouseState(presentation.Snapshot{
		Effects: []presentation.MouseEffect{{Button: input.ButtonRight, Pressed: true}},
		Scroll:  &presentation.ScrollHint{Axis: presentation.AxisVertical, Direction: 1},
	})
	if !scrolling.Right || !scrolling.Scrolling || scrolling.Scroll != inputvisual.ScrollUp {
		t.Fatalf("scrolling state = %+v", scrolling)
	}
}

func TestBuildOverlayKeepsMouseWhenIdle(t *testing.T) {
	withMouse := buildOverlay(presentation.Snapshot{}, false, true)
	if withMouse.Empty() || withMouse.Mouse == nil {
		t.Fatalf("mouse overlay empty when idle: %+v", withMouse)
	}
	if *withMouse.Mouse != (inputvisual.MouseIconState{}) {
		t.Fatalf("idle mouse state = %+v", withMouse.Mouse)
	}
	keysOnly := buildOverlay(presentation.Snapshot{}, true, false)
	if !keysOnly.Empty() || keysOnly.Mouse != nil {
		t.Fatalf("empty keys-only overlay = %+v", keysOnly)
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

func TestKeyboardKeysShowCountOncePerGroup(t *testing.T) {
	completed := []presentation.CompletedGroup{{
		Keys:  []input.KeyLabel{textKey("A"), textKey("B")},
		IDs:   []int{11, 12},
		Count: 3,
	}}
	view := buildKeyboardKeys(presentation.KeyboardView{Completed: completed})
	if len(view) != 2 {
		t.Fatalf("keys = %d, want 2", len(view))
	}
	if view[0].Count != 0 || view[1].Count != 3 {
		t.Fatalf("counts = %d, %d", view[0].Count, view[1].Count)
	}
}

func TestKeyboardKeysDropRepeatedGroupThatDoesNotFit(t *testing.T) {
	completed := []presentation.CompletedGroup{{
		Keys:  []input.KeyLabel{textKey("PageDown")},
		Count: 999999999,
	}}
	for range 4 {
		completed = append(completed, presentation.CompletedGroup{
			Keys: []input.KeyLabel{textKey("PageDownLongLabel")},
		})
	}
	view := buildKeyboardKeys(presentation.KeyboardView{Completed: completed})
	if len(view) != 4 {
		t.Fatalf("keys = %d, want 4", len(view))
	}
	for _, item := range view {
		if item.Label.Text != "PageDownLongLabel" {
			t.Fatalf("partially kept repeated group: %+v", view)
		}
	}
}

func TestKeyboardKeysMergeHeldRepeatIntoExistingGroup(t *testing.T) {
	completed := []presentation.CompletedGroup{{
		Keys:  []input.KeyLabel{textKey("A")},
		IDs:   []int{11},
		Count: 1,
	}}
	held := buildKeyboardKeys(presentation.KeyboardView{
		Completed:  completed,
		Current:    []input.KeyLabel{textKey("A")},
		CurrentIDs: []int{12},
	})
	if len(held) != 1 || held[0].ID != 11 || held[0].Count != 2 || !held[0].Pressed {
		t.Fatalf("held repeat = %+v", held)
	}
	completed[0].Count = 2
	released := buildKeyboardKeys(presentation.KeyboardView{Completed: completed})
	if len(released) != 1 || released[0].ID != 11 || released[0].Count != 2 || released[0].Pressed {
		t.Fatalf("released repeat = %+v", released)
	}
}
