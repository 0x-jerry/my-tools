package overlay

import (
	"my-tools/internal/components/inputvisual"
	"my-tools/tools/input-visualizer/input"
	"my-tools/tools/input-visualizer/presentation"
	"slices"
)

const (
	overlayWidth    = 600
	rowGap          = 6
	keyHeight       = inputvisual.KeycapHeight
	keyGap          = 6
	mouseIconHeight = 84
	mouseIconWidth  = 56
	overlayHeight   = mouseIconHeight + rowGap + keyHeight
	overlayMargin   = 24
	maxKeyUnits     = 10
)

type presentationAxis = presentation.Axis

type keyItem struct {
	Label   input.KeyLabel
	Width   float32
	Pressed bool
}

type overlayView struct {
	Keys     []keyItem
	Mouse    *inputvisual.MouseIconState
	Position string
	Width    int
	Height   int
}

func (v overlayView) Empty() bool { return len(v.Keys) == 0 && v.Mouse == nil }

func measureKey(itemKey input.KeyLabel, pressed bool) keyItem {
	width := float32(100)
	if itemKey.Text != "" {
		width = inputvisual.KeycapWidth(itemKey.Text)
	}
	if width > 112 {
		width = 112
	}
	return keyItem{Label: itemKey, Width: width, Pressed: pressed}
}

func keyWeight(label input.KeyLabel) int {
	if label.Text != "" && len([]rune(label.Text)) == 1 {
		return 1
	}
	return 2
}

func buildOverlay(snap presentation.Snapshot, showKeyboard, showMouse bool) overlayView {
	view := overlayView{Width: overlayWidth, Height: overlayHeight}
	if showKeyboard {
		view.Keys = buildKeyboardKeys(snap.Keyboard)
	}
	if showMouse {
		view.Mouse = buildMouseState(snap)
	}
	return view
}

func buildKeyboardKeys(snap presentation.KeyboardView) []keyItem {
	type weightedKey struct {
		item   keyItem
		weight int
	}
	var seq []weightedKey
	for _, group := range snap.Completed {
		for _, label := range group.Keys {
			seq = append(seq, weightedKey{measureKey(label, false), keyWeight(label)})
		}
	}
	for _, label := range snap.Current {
		seq = append(seq, weightedKey{measureKey(label, true), keyWeight(label)})
	}
	units := 0
	start := len(seq)
	for i, s := range slices.Backward(seq) {
		if units+s.weight > maxKeyUnits {
			break
		}
		units += s.weight
		start = i
	}
	if start == len(seq) {
		return nil
	}
	keys := make([]keyItem, 0, len(seq)-start)
	for _, entry := range seq[start:] {
		keys = append(keys, entry.item)
	}
	return keys
}

func buildMouseState(snap presentation.Snapshot) *inputvisual.MouseIconState {
	var state inputvisual.MouseIconState
	active := false
	if len(snap.Effects) > 0 {
		latest := snap.Effects[len(snap.Effects)-1]
		switch latest.Button {
		case input.ButtonLeft:
			state.Left = true
		case input.ButtonRight:
			state.Right = true
		case input.ButtonMiddle:
			state.Middle = true
		}
		active = true
	}
	if snap.Scroll != nil {
		state.Scrolling = true
		state.Scroll = scrollDirection(snap.Scroll.Axis, snap.Scroll.Direction)
		active = true
	}
	if !active {
		return nil
	}
	return &state
}
