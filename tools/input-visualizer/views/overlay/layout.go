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
	ID      int
	Label   input.KeyLabel
	Width   float32
	Count   int
	Pressed bool
	Leaving bool
}

type overlayView struct {
	Keys           []keyItem
	Mouse          *inputvisual.MouseIconState
	Position       string
	Width          int
	Height         int
	HighlightColor string
}

func (v overlayView) Empty() bool { return len(v.Keys) == 0 && v.Mouse == nil }

func measureKey(id int, itemKey input.KeyLabel, pressed bool) keyItem {
	width := float32(100)
	if itemKey.Text != "" {
		width = inputvisual.KeycapWidth(itemKey.Text)
	}
	if width > 112 {
		width = 112
	}
	return keyItem{ID: id, Label: itemKey, Width: width, Pressed: pressed}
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
	type keyGroup struct {
		items  []keyItem
		units  int
		width  float32
		atomic bool
	}
	buildGroup := func(keys []input.KeyLabel, ids []int, pressed bool, count int) keyGroup {
		if count < 1 {
			count = 1
		}
		group := keyGroup{atomic: count > 1}
		for i, label := range keys {
			id := 0
			if i < len(ids) && ids[i] != 0 {
				id = ids[i]
			}
			item := measureKey(id, label, pressed)
			if i == len(keys)-1 && count > 1 {
				item.Count = count
			}
			group.items = append(group.items, item)
			group.units += keyWeight(label)
			if i > 0 {
				group.width += keyGap
			}
			group.width += inputvisual.KeycapCountWidth(item.Width, item.Count)
		}
		return group
	}

	currentMerged := len(snap.Current) > 0 && len(snap.Completed) > 0 &&
		presentation.SameDisplayKeys(snap.Completed[len(snap.Completed)-1].Keys, snap.Current)
	groups := make([]keyGroup, 0, len(snap.Completed)+1)
	for i, group := range snap.Completed {
		count := group.Count
		pressed := false
		if currentMerged && i == len(snap.Completed)-1 {
			count++
			pressed = true
		}
		groups = append(groups, buildGroup(group.Keys, group.IDs, pressed, count))
	}
	if len(snap.Current) > 0 && !currentMerged {
		groups = append(groups, buildGroup(snap.Current, snap.CurrentIDs, true, 1))
	}

	var selected []keyItem
	units := 0
	width := float32(0)
	done := false
	for gi := len(groups) - 1; gi >= 0 && !done; gi-- {
		group := groups[gi]
		if group.atomic {
			gap := float32(0)
			if len(selected) > 0 {
				gap = keyGap
			}
			if units+group.units > maxKeyUnits || width+gap+group.width > float32(overlayWidth) {
				break
			}
			for _, v := range slices.Backward(group.items) {
				selected = append(selected, v)
			}
			units += group.units
			width += gap + group.width
			continue
		}
		for _, item := range slices.Backward(group.items) {
			gap := float32(0)
			if len(selected) > 0 {
				gap = keyGap
			}
			itemWidth := inputvisual.KeycapCountWidth(item.Width, item.Count)
			if units+keyWeight(item.Label) > maxKeyUnits || width+gap+itemWidth > float32(overlayWidth) {
				done = true
				break
			}
			selected = append(selected, item)
			units += keyWeight(item.Label)
			width += gap + itemWidth
		}
	}
	slices.Reverse(selected)
	return selected
}

func buildMouseState(snap presentation.Snapshot) *inputvisual.MouseIconState {
	state := inputvisual.MouseIconState{}
	for _, effect := range snap.Effects {
		if !effect.Pressed {
			continue
		}
		switch effect.Button {
		case input.ButtonLeft:
			state.Left = true
		case input.ButtonRight:
			state.Right = true
		case input.ButtonMiddle:
			state.Middle = true
		}
	}
	if snap.Scroll != nil {
		state.Scrolling = true
		state.Scroll = scrollDirection(snap.Scroll.Axis, snap.Scroll.Direction)
	}
	return &state
}
