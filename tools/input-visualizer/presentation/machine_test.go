package presentation

import (
	"testing"
	"time"

	"my-tools/tools/input-visualizer/input"
)

func keyEvent(kind input.Kind, scan uint32, special input.SpecialKey, text string) input.Event {
	return input.Event{
		Kind: kind,
		Key: input.Key{
			ID:    input.KeyID{Scan: scan},
			Label: input.KeyLabel{Special: special, Text: text},
		},
		DisplayID: 1,
	}
}

func TestComboGroupingRepeatAndCompletion(t *testing.T) {
	m := New()
	t0 := time.Unix(100, 0)
	m.Apply(keyEvent(input.KeyDown, 1, input.SpecialCtrlLeft, ""), t0)
	m.Apply(keyEvent(input.KeyDown, 2, input.SpecialShiftLeft, ""), t0)
	m.Apply(keyEvent(input.KeyDown, 3, input.SpecialNone, "A"), t0)
	// Auto-repeat while A is held must not create another key.
	m.Apply(keyEvent(input.KeyDown, 3, input.SpecialNone, "A"), t0.Add(50*time.Millisecond))
	snap := m.Snapshot()
	if len(snap.Keyboard.Current) != 3 || snap.Keyboard.Current[0].Special != input.SpecialCtrlLeft ||
		snap.Keyboard.Current[1].Special != input.SpecialShiftLeft || snap.Keyboard.Current[2].Text != "A" {
		t.Fatalf("current = %+v", snap.Keyboard.Current)
	}
	if len(snap.Keyboard.Completed) != 0 {
		t.Fatal("group completed while still held")
	}
	m.Apply(keyEvent(input.KeyUp, 1, input.SpecialCtrlLeft, ""), t0.Add(100*time.Millisecond))
	m.Apply(keyEvent(input.KeyUp, 2, input.SpecialShiftLeft, ""), t0.Add(100*time.Millisecond))
	m.Apply(keyEvent(input.KeyUp, 3, input.SpecialNone, "A"), t0.Add(100*time.Millisecond))
	snap = m.Snapshot()
	if len(snap.Keyboard.Current) != 0 || len(snap.Keyboard.Completed) != 1 {
		t.Fatalf("after release = %+v", snap.Keyboard)
	}
	if len(snap.Keyboard.Completed[0].Keys) != 3 {
		t.Fatalf("completed keys = %+v", snap.Keyboard.Completed[0].Keys)
	}
	m.Advance(t0.Add(100*time.Millisecond + CompletedDuration - time.Millisecond))
	if len(m.Snapshot().Keyboard.Completed) != 1 {
		t.Fatal("completed group expired too early")
	}
	m.Advance(t0.Add(100*time.Millisecond + CompletedDuration))
	if len(m.Snapshot().Keyboard.Completed) != 0 {
		t.Fatal("completed group did not expire")
	}
}

func TestKeepsThreeRecentGroups(t *testing.T) {
	m := New()
	t0 := time.Unix(200, 0)
	for i, ch := range []string{"A", "B", "C", "D"} {
		at := t0.Add(time.Duration(i) * 100 * time.Millisecond)
		m.Apply(keyEvent(input.KeyDown, uint32(i+1), input.SpecialNone, ch), at)
		m.Apply(keyEvent(input.KeyUp, uint32(i+1), input.SpecialNone, ch), at.Add(20*time.Millisecond))
	}
	snap := m.Snapshot()
	if len(snap.Keyboard.Completed) != MaxCompleted {
		t.Fatalf("completed = %d", len(snap.Keyboard.Completed))
	}
	if snap.Keyboard.Completed[0].Keys[0].Text != "B" || snap.Keyboard.Completed[2].Keys[0].Text != "D" {
		t.Fatalf("completed order = %+v", snap.Keyboard.Completed)
	}
}

func TestClickEffectsAndDeadlines(t *testing.T) {
	m := New()
	t0 := time.Unix(300, 0)
	down := input.Event{Kind: input.MouseDown, Button: input.ButtonLeft, Point: input.Point{X: 10, Y: 20}, DisplayID: 1}
	m.Apply(down, t0)
	snap := m.Snapshot()
	if len(snap.Effects) != 1 || !snap.Effects[0].Pressed {
		t.Fatalf("effects = %+v", snap.Effects)
	}
	if _, ok := m.NextDeadline(t0); ok {
		t.Fatal("pressed ring should not need frame deadlines")
	}
	m.Apply(input.Event{Kind: input.MouseUp, Button: input.ButtonLeft, DisplayID: 1}, t0.Add(100*time.Millisecond))
	deadline, ok := m.NextDeadline(t0.Add(100 * time.Millisecond))
	if !ok || !deadline.Equal(t0.Add(100*time.Millisecond+FrameInterval)) {
		t.Fatalf("deadline = %v %v", deadline, ok)
	}
	m.Advance(t0.Add(100*time.Millisecond + ClickDuration - time.Millisecond))
	if len(m.Snapshot().Effects) != 1 {
		t.Fatal("effect expired early")
	}
	m.Advance(t0.Add(100*time.Millisecond + ClickDuration))
	if len(m.Snapshot().Effects) != 0 {
		t.Fatal("effect did not expire")
	}
	if _, ok := m.NextDeadline(t0.Add(time.Second)); ok {
		t.Fatal("empty machine should have no deadline")
	}
}

func TestMaxFourClickEffectsAndDoubleClick(t *testing.T) {
	m := New()
	t0 := time.Unix(400, 0)
	for i := range 5 {
		m.Apply(input.Event{Kind: input.MouseDown, Button: input.ButtonRight, Point: input.Point{X: i}, DisplayID: 1}, t0)
		m.Apply(input.Event{Kind: input.MouseUp, Button: input.ButtonRight, DisplayID: 1}, t0)
	}
	snap := m.Snapshot()
	if len(snap.Effects) != MaxEffects {
		t.Fatalf("effects = %d", len(snap.Effects))
	}
	if snap.Effects[0].ID == snap.Effects[1].ID {
		t.Fatal("effects should have distinct IDs")
	}
}

func TestWheelDirectionFollowsLatestTickAndExpires(t *testing.T) {
	m := New()
	t0 := time.Unix(500, 0)
	wheel := func(v, h int32, at time.Time) {
		m.Apply(input.Event{Kind: input.Wheel, WheelY: v, WheelX: h, Point: input.Point{X: 5, Y: 5}, DisplayID: 1}, at)
	}
	wheel(120, 0, t0)
	wheel(120, 0, t0.Add(100*time.Millisecond))
	scroll := m.Snapshot().Scroll
	if scroll == nil || scroll.Axis != AxisVertical || scroll.Direction != 1 {
		t.Fatalf("scroll = %+v", scroll)
	}
	wheel(-120, 0, t0.Add(200*time.Millisecond))
	if scroll := m.Snapshot().Scroll; scroll == nil || scroll.Axis != AxisVertical || scroll.Direction != -1 {
		t.Fatalf("reversed scroll = %+v", scroll)
	}
	wheel(120, 0, t0.Add(300*time.Millisecond))
	if scroll := m.Snapshot().Scroll; scroll == nil || scroll.Direction != 1 {
		t.Fatalf("forward scroll = %+v", scroll)
	}
	wheel(0, 120, t0.Add(400*time.Millisecond))
	scroll = m.Snapshot().Scroll
	if scroll == nil || scroll.Axis != AxisHorizontal || scroll.Direction != 1 {
		t.Fatalf("horizontal scroll = %+v", scroll)
	}
	deadline, ok := m.NextDeadline(t0.Add(400 * time.Millisecond))
	if !ok || !deadline.Equal(t0.Add(400*time.Millisecond+ScrollIdle)) {
		t.Fatalf("scroll deadline = %v %v", deadline, ok)
	}
	wheel(0, 0, t0.Add(410*time.Millisecond))
	if m.Snapshot().Scroll != nil {
		t.Fatal("zero wheel event did not cancel scroll")
	}
	wheel(0, 120, t0.Add(420*time.Millisecond))
	m.Advance(t0.Add(420*time.Millisecond + ScrollIdle))
	if m.Snapshot().Scroll != nil {
		t.Fatal("scroll hint did not expire")
	}
}

func TestClearAndClearMouse(t *testing.T) {
	m := New()
	t0 := time.Unix(600, 0)
	m.Apply(keyEvent(input.KeyDown, 1, input.SpecialNone, "A"), t0)
	m.Apply(input.Event{Kind: input.MouseDown, Button: input.ButtonLeft, DisplayID: 1}, t0)
	m.ClearMouse()
	snap := m.Snapshot()
	if len(snap.Effects) != 0 || len(snap.Keyboard.Current) != 1 {
		t.Fatalf("clear mouse = %+v", snap)
	}
	m.Clear()
	if !m.Snapshot().Empty() {
		t.Fatal("clear left state")
	}
	if _, ok := m.NextDeadline(t0); ok {
		t.Fatal("cleared machine should have no deadline")
	}
}

func TestSnapshotCarriesInstanceAndScrollIDs(t *testing.T) {
	m := New()
	t0 := time.Unix(700, 0)
	m.Apply(keyEvent(input.KeyDown, 1, input.SpecialNone, "A"), t0)
	snap := m.Snapshot()
	if len(snap.Keyboard.CurrentIDs) != 1 || snap.Keyboard.CurrentIDs[0] == 0 {
		t.Fatalf("current ids = %v", snap.Keyboard.CurrentIDs)
	}
	id := snap.Keyboard.CurrentIDs[0]
	m.Apply(keyEvent(input.KeyUp, 1, input.SpecialNone, "A"), t0.Add(10*time.Millisecond))
	snap = m.Snapshot()
	if len(snap.Keyboard.Completed) != 1 || len(snap.Keyboard.Completed[0].IDs) != 1 ||
		snap.Keyboard.Completed[0].IDs[0] != id {
		t.Fatalf("completed ids = %+v", snap.Keyboard.Completed)
	}
	wheel := func(at time.Time) *ScrollHint {
		m.Apply(input.Event{Kind: input.Wheel, WheelY: 120, Point: input.Point{X: 1, Y: 1}, DisplayID: 1}, at)
		return m.Snapshot().Scroll
	}
	first := wheel(t0)
	if first == nil || first.ID == 0 {
		t.Fatalf("first scroll = %+v", first)
	}
	second := wheel(t0.Add(100 * time.Millisecond))
	if second == nil || second.ID == first.ID {
		t.Fatalf("scroll ids did not change: %+v %+v", first, second)
	}
}

func TestRepeatedKeysMergeAndRefreshExpiry(t *testing.T) {
	m := New()
	t0 := time.Unix(600, 0)
	press := func(scan uint32, text string, at time.Time) {
		m.Apply(keyEvent(input.KeyDown, scan, input.SpecialNone, text), at)
		m.Apply(keyEvent(input.KeyUp, scan, input.SpecialNone, text), at.Add(20*time.Millisecond))
	}
	for i := range 4 {
		press(1, "A", t0.Add(time.Duration(i)*100*time.Millisecond))
	}
	snap := m.Snapshot()
	if len(snap.Keyboard.Completed) != 1 || snap.Keyboard.Completed[0].Count != 4 {
		t.Fatalf("completed = %+v", snap.Keyboard.Completed)
	}
	if len(snap.Keyboard.Completed[0].IDs) != 1 || snap.Keyboard.Completed[0].IDs[0] != 1 {
		t.Fatalf("repeated group should keep its original key id: %+v", snap.Keyboard.Completed[0].IDs)
	}
	m.Advance(t0.Add(3*100*time.Millisecond + 20*time.Millisecond + CompletedDuration - time.Millisecond))
	if len(m.Snapshot().Keyboard.Completed) != 1 {
		t.Fatal("repeat did not refresh expiry")
	}
	m.Advance(t0.Add(3*100*time.Millisecond + 20*time.Millisecond + CompletedDuration))
	if len(m.Snapshot().Keyboard.Completed) != 0 {
		t.Fatal("repeated group did not expire")
	}
	press(1, "A", t0.Add(5*time.Second))
	snap = m.Snapshot()
	if len(snap.Keyboard.Completed) != 1 || snap.Keyboard.Completed[0].Count != 1 {
		t.Fatalf("count after expiry = %+v", snap.Keyboard.Completed)
	}
}

func TestRepeatedKeysSplitOnDifferentInput(t *testing.T) {
	m := New()
	t0 := time.Unix(700, 0)
	press := func(scan uint32, text string, at time.Time) {
		m.Apply(keyEvent(input.KeyDown, scan, input.SpecialNone, text), at)
		m.Apply(keyEvent(input.KeyUp, scan, input.SpecialNone, text), at)
	}
	press(1, "A", t0)
	press(1, "A", t0.Add(time.Millisecond))
	press(2, "B", t0.Add(2*time.Millisecond))
	press(1, "A", t0.Add(3*time.Millisecond))
	snap := m.Snapshot()
	if len(snap.Keyboard.Completed) != 3 {
		t.Fatalf("completed = %+v", snap.Keyboard.Completed)
	}
	if snap.Keyboard.Completed[0].Count != 2 || snap.Keyboard.Completed[1].Count != 1 ||
		snap.Keyboard.Completed[2].Count != 1 {
		t.Fatalf("counts = %+v", snap.Keyboard.Completed)
	}
}

func TestRepeatedCombosIgnoreModifierSide(t *testing.T) {
	m := New()
	t0 := time.Unix(800, 0)
	combo := func(ctrl uint32, side input.SpecialKey, at time.Time) {
		m.Apply(keyEvent(input.KeyDown, ctrl, side, ""), at)
		m.Apply(keyEvent(input.KeyDown, 9, input.SpecialNone, "C"), at)
		m.Apply(keyEvent(input.KeyUp, ctrl, side, ""), at)
		m.Apply(keyEvent(input.KeyUp, 9, input.SpecialNone, "C"), at)
	}
	combo(2, input.SpecialCtrlLeft, t0)
	combo(3, input.SpecialCtrlRight, t0.Add(time.Millisecond))
	snap := m.Snapshot()
	if len(snap.Keyboard.Completed) != 1 || snap.Keyboard.Completed[0].Count != 2 ||
		len(snap.Keyboard.Completed[0].Keys) != 2 {
		t.Fatalf("completed = %+v", snap.Keyboard.Completed)
	}
}

func TestHeldKeyDoesNotCountUntilRelease(t *testing.T) {
	m := New()
	t0 := time.Unix(900, 0)
	m.Apply(keyEvent(input.KeyDown, 1, input.SpecialNone, "A"), t0)
	m.Apply(keyEvent(input.KeyUp, 1, input.SpecialNone, "A"), t0)
	m.Apply(keyEvent(input.KeyDown, 1, input.SpecialNone, "A"), t0.Add(100*time.Millisecond))
	m.Apply(keyEvent(input.KeyDown, 1, input.SpecialNone, "A"), t0.Add(150*time.Millisecond))
	snap := m.Snapshot()
	if len(snap.Keyboard.Current) != 1 || len(snap.Keyboard.Completed) != 1 ||
		snap.Keyboard.Completed[0].Count != 1 {
		t.Fatalf("held repeat changed count: %+v", snap.Keyboard)
	}
	m.Apply(keyEvent(input.KeyUp, 1, input.SpecialNone, "A"), t0.Add(200*time.Millisecond))
	snap = m.Snapshot()
	if len(snap.Keyboard.Current) != 0 || len(snap.Keyboard.Completed) != 1 ||
		snap.Keyboard.Completed[0].Count != 2 {
		t.Fatalf("release did not merge repeat: %+v", snap.Keyboard)
	}
}
