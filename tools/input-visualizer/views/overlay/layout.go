package overlay

import (
	"my-tools/internal/components/inputvisual"
	"my-tools/tools/input-visualizer/input"
	"my-tools/tools/input-visualizer/presentation"
)

const (
	overlayMaxWidth = 720
	keyHeight       = inputvisual.KeycapHeight
	keyGap          = 6
	overlayPadH     = 12
	overlayPadV     = 10
	groupGap        = 6
	mouseIconHeight = 84
	mouseIconWidth  = 56
	surfacePad      = 8
	overlayMargin   = 24
)

type presentationAxis = presentation.Axis

type keyItem struct {
	Label   input.KeyLabel
	Width   float32
	Pressed bool
}

type keyRow struct {
	Keys []keyItem
}

type keyGroup struct {
	Rows    []keyRow
	Pressed bool
}

type overlayView struct {
	Groups []keyGroup
	Mouse  *inputvisual.MouseIconState
	Width  int
	Height int
}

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

func buildOverlay(snap presentation.Snapshot, showKeyboard, showMouse bool) overlayView {
	var groups []keyGroup
	if showKeyboard {
		groups = buildKeyboardGroups(snap.Keyboard)
	}
	var mouse *inputvisual.MouseIconState
	if showMouse {
		mouse = buildMouseState(snap)
	}
	if len(groups) == 0 && mouse == nil {
		return overlayView{}
	}
	contentWidth := 0
	contentHeight := 0
	children := 0
	for _, group := range groups {
		height := 0
		for ri, row := range group.Rows {
			if ri > 0 {
				height += keyGap
			}
			height += keyHeight
			width := 0
			for ki, item := range row.Keys {
				if ki > 0 {
					width += keyGap
				}
				width += int(item.Width)
			}
			if width > contentWidth {
				contentWidth = width
			}
		}
		if children > 0 {
			contentHeight += groupGap
		}
		contentHeight += height
		children++
	}
	if mouse != nil {
		if mouseIconWidth > contentWidth {
			contentWidth = mouseIconWidth
		}
		if children > 0 {
			contentHeight += groupGap
		}
		contentHeight += mouseIconHeight
		children++
	}
	return overlayView{
		Groups: groups,
		Mouse:  mouse,
		Width:  contentWidth + overlayPadH*2 + surfacePad*2,
		Height: contentHeight + overlayPadV*2 + surfacePad*2,
	}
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

func buildKeyboardGroups(snap presentation.KeyboardView) []keyGroup {
	var groups [][]input.KeyLabel
	if len(snap.Current) > 0 {
		groups = append(groups, snap.Current)
	}
	for _, g := range snap.Completed {
		if len(g.Keys) > 0 {
			groups = append(groups, g.Keys)
		}
	}
	if len(groups) == 0 {
		return nil
	}
	var out []keyGroup
	for gi, labels := range groups {
		group := keyGroup{Pressed: gi == 0 && len(snap.Current) > 0}
		var row keyRow
		rowWidth := float32(0)
		for _, label := range labels {
			item := measureKey(label, group.Pressed)
			add := item.Width
			if len(row.Keys) > 0 {
				add += keyGap
			}
			if len(row.Keys) > 0 && rowWidth+add > overlayMaxWidth {
				group.Rows = append(group.Rows, row)
				row = keyRow{}
				rowWidth = 0
				add = item.Width
			}
			row.Keys = append(row.Keys, item)
			rowWidth += add
		}
		if len(row.Keys) > 0 {
			group.Rows = append(group.Rows, row)
		}
		out = append(out, group)
	}
	return out
}
