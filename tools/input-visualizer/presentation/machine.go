package presentation

import (
	"sort"
	"time"

	"my-tools/tools/input-visualizer/input"
)

type heldKey struct {
	id  input.KeyID
	key input.KeyLabel
	seq int
}

type scrollState struct {
	displayID  int64
	id         int
	point      input.Point
	vertical   int
	horizontal int
	expiresAt  time.Time
}

// Machine reduces input events into display snapshots.
type Machine struct {
	held       []heldKey
	group      []heldKey
	seq        int
	nextID     int
	completed  []CompletedGroup
	effects    []MouseEffect
	scroll     *scrollState
	keyboardID int64
	displayID  int64
}

// New creates an empty state machine.
func New() *Machine { return &Machine{} }

// Clear removes all current state.
func (m *Machine) Clear() {
	m.held = nil
	m.group = nil
	m.completed = nil
	m.effects = nil
	m.scroll = nil
	m.keyboardID = 0
	m.displayID = 0
	m.seq = 0
	m.nextID = 0
}

// Apply updates the state with one event at time now.
func (m *Machine) Apply(ev input.Event, now time.Time) {
	m.Advance(now)
	if ev.DisplayID != 0 {
		m.displayID = ev.DisplayID
	}
	switch ev.Kind {
	case input.KeyDown:
		m.keyDown(ev, now)
	case input.KeyUp:
		m.keyUp(ev, now)
	case input.MouseDown:
		m.mouseDown(ev, now)
	case input.MouseUp:
		m.mouseUp(ev, now)
	case input.Wheel:
		m.wheel(ev, now)
	}
}

func (m *Machine) keyDown(ev input.Event, now time.Time) {
	for _, h := range m.held {
		if h.id == ev.Key.ID {
			return
		}
	}
	m.seq++
	entry := heldKey{id: ev.Key.ID, key: ev.Key.Label, seq: m.seq}
	m.held = append(m.held, entry)
	m.group = append(m.group, entry)
	if ev.DisplayID != 0 {
		m.keyboardID = ev.DisplayID
	}
}

func (m *Machine) keyUp(ev input.Event, now time.Time) {
	index := -1
	for i, h := range m.held {
		if h.id == ev.Key.ID {
			index = i
			break
		}
	}
	if index < 0 {
		return
	}
	m.held = append(m.held[:index], m.held[index+1:]...)
	if len(m.held) == 0 {
		keys := orderedKeys(m.group)
		expires := now.Add(CompletedDuration)
		if n := len(m.completed); n > 0 && SameDisplayKeys(m.completed[n-1].Keys, keys) {
			g := &m.completed[n-1]
			if g.Count < 1 {
				g.Count = 1
			}
			g.Count++
			g.ExpiresAt = expires
		} else {
			m.completed = append(m.completed, CompletedGroup{
				Keys:      keys,
				IDs:       orderedIDs(m.group),
				Count:     1,
				ExpiresAt: expires,
			})
			if len(m.completed) > MaxCompleted {
				m.completed = append([]CompletedGroup(nil), m.completed[len(m.completed)-MaxCompleted:]...)
			}
		}
		m.group = nil
	}
}

// SameDisplayKeys reports whether two key sequences render the same modifiers and labels.
func SameDisplayKeys(a, b []input.KeyLabel) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Text != b[i].Text || displaySpecial(a[i].Special) != displaySpecial(b[i].Special) {
			return false
		}
	}
	return true
}

func displaySpecial(s input.SpecialKey) input.SpecialKey {
	switch s {
	case input.SpecialCtrlRight:
		return input.SpecialCtrlLeft
	case input.SpecialAltRight:
		return input.SpecialAltLeft
	case input.SpecialShiftRight:
		return input.SpecialShiftLeft
	case input.SpecialWinRight:
		return input.SpecialWinLeft
	}
	return s
}

func orderedHeld(held []heldKey) []heldKey {
	group := append([]heldKey(nil), held...)
	sort.SliceStable(group, func(i, j int) bool {
		ri, rj := modifierRank(group[i].key.Special), modifierRank(group[j].key.Special)
		if ri != rj {
			return ri < rj
		}
		return group[i].seq < group[j].seq
	})
	return group
}

func orderedKeys(held []heldKey) []input.KeyLabel {
	group := orderedHeld(held)
	out := make([]input.KeyLabel, 0, len(group))
	for _, h := range group {
		out = append(out, h.key)
	}
	return out
}

func orderedIDs(held []heldKey) []int {
	group := orderedHeld(held)
	out := make([]int, 0, len(group))
	for _, h := range group {
		out = append(out, h.seq)
	}
	return out
}

func modifierRank(s input.SpecialKey) int {
	switch s {
	case input.SpecialCtrlLeft, input.SpecialCtrlRight:
		return 0
	case input.SpecialAltLeft, input.SpecialAltRight:
		return 1
	case input.SpecialShiftLeft, input.SpecialShiftRight:
		return 2
	case input.SpecialWinLeft, input.SpecialWinRight:
		return 3
	}
	return 4
}

func (m *Machine) mouseDown(ev input.Event, now time.Time) {
	m.nextID++
	effect := MouseEffect{
		ID: m.nextID, DisplayID: ev.DisplayID, Point: ev.Point,
		Button: ev.Button, Pressed: true, Duration: ClickDuration,
	}
	m.effects = append(m.effects, effect)
	if len(m.effects) > MaxEffects {
		m.effects = append([]MouseEffect(nil), m.effects[len(m.effects)-MaxEffects:]...)
	}
}

func (m *Machine) mouseUp(ev input.Event, now time.Time) {
	for i := len(m.effects) - 1; i >= 0; i-- {
		e := &m.effects[i]
		if e.Pressed && e.Button == ev.Button {
			e.Pressed = false
			e.ReleasedAt = now
			return
		}
	}
}

func (m *Machine) wheel(ev input.Event, now time.Time) {
	if m.scroll == nil || m.scroll.displayID != ev.DisplayID {
		m.scroll = &scrollState{displayID: ev.DisplayID, point: ev.Point}
	}
	m.scroll.point = ev.Point
	m.scroll.vertical = int(ev.WheelY)
	m.scroll.horizontal = int(ev.WheelX)
	if m.scroll.vertical == 0 && m.scroll.horizontal == 0 {
		m.scroll = nil
		return
	}
	m.nextID++
	m.scroll.id = m.nextID
	m.scroll.expiresAt = now.Add(ScrollIdle)
}

// Advance expires completed groups, rings and scroll hints at now.
func (m *Machine) Advance(now time.Time) {
	kept := m.completed[:0]
	for _, g := range m.completed {
		if now.Before(g.ExpiresAt) {
			kept = append(kept, g)
		}
	}
	m.completed = kept
	if len(m.completed) > MaxCompleted {
		m.completed = append([]CompletedGroup(nil), m.completed[len(m.completed)-MaxCompleted:]...)
	}

	effects := m.effects[:0]
	for _, e := range m.effects {
		if e.Pressed || now.Before(e.ReleasedAt.Add(e.Duration)) {
			effects = append(effects, e)
		}
	}
	m.effects = effects

	if m.scroll != nil && !now.Before(m.scroll.expiresAt) {
		m.scroll = nil
	}
}

// ClearMouse removes click rings and scroll hints but keeps held keys.
func (m *Machine) ClearMouse() {
	m.effects = nil
	m.scroll = nil
	if m.keyboardID != 0 {
		m.displayID = m.keyboardID
	}
}

// NextDeadline returns the next time a frame or expiry is needed.
func (m *Machine) NextDeadline(now time.Time) (time.Time, bool) {
	var next time.Time
	found := false
	consider := func(t time.Time) {
		if !found || t.Before(next) {
			next, found = t, true
		}
	}
	for _, e := range m.effects {
		if e.Pressed {
			continue
		}
		frame := now.Add(FrameInterval)
		end := e.ReleasedAt.Add(e.Duration)
		if end.Before(frame) {
			frame = end
		}
		consider(frame)
	}
	for _, g := range m.completed {
		consider(g.ExpiresAt)
	}
	if m.scroll != nil {
		consider(m.scroll.expiresAt)
	}
	return next, found
}

// Snapshot returns an immutable copy of the visible state.
func (m *Machine) Snapshot() Snapshot {
	snap := Snapshot{DisplayID: m.displayID}
	snap.Keyboard.DisplayID = m.keyboardID
	if len(m.held) > 0 {
		snap.Keyboard.Current = orderedKeys(m.held)
		snap.Keyboard.CurrentIDs = orderedIDs(m.held)
	}
	for _, g := range m.completed {
		keys := append([]input.KeyLabel(nil), g.Keys...)
		ids := append([]int(nil), g.IDs...)
		snap.Keyboard.Completed = append(snap.Keyboard.Completed, CompletedGroup{Keys: keys, IDs: ids, Count: g.Count, ExpiresAt: g.ExpiresAt})
	}
	snap.Effects = append([]MouseEffect(nil), m.effects...)
	if m.scroll != nil {
		axis, dir := input.WheelDirection(m.scroll.vertical, m.scroll.horizontal)
		if dir != 0 {
			snap.Scroll = &ScrollHint{
				DisplayID: m.scroll.displayID, ID: m.scroll.id, Point: m.scroll.point,
				Axis: Axis(axis), Direction: dir, ExpiresAt: m.scroll.expiresAt,
			}
		}
	}
	return snap
}
