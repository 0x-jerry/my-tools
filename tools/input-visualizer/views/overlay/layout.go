package overlay

import (
	"time"

	"my-tools/internal/components/inputvisual"
	"my-tools/tools/input-visualizer/input"
	"my-tools/tools/input-visualizer/presentation"
)

const (
	overlayMaxWidth = 720
	keyHeight       = 36
	keyGap          = 6
	overlayPadH     = 12
	overlayPadV     = 10
	groupGap        = 6
	effectSize      = 84
	scrollItemWidth = 96
	surfacePad      = 8
	overlayMargin   = 24
)

type presentationAxis = presentation.Axis

type effectKind int

const (
	effectClick effectKind = iota
	effectScroll
)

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

type mouseItem struct {
	Kind      effectKind
	Button    input.Button
	Pressed   bool
	Progress  float64
	Axis      presentationAxis
	Direction int
	Width     int
}

type overlayView struct {
	Groups    []keyGroup
	MouseRows [][]mouseItem
	Width     int
	Height    int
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

func buildOverlay(snap presentation.Snapshot, showKeyboard, showMouse bool, now time.Time) overlayView {
	var groups []keyGroup
	var mouseRows [][]mouseItem
	if showKeyboard {
		groups = buildKeyboardGroups(snap.Keyboard)
	}
	if showMouse {
		mouseRows = buildMouseRows(snap, now)
	}
	if len(groups) == 0 && len(mouseRows) == 0 {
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
	for _, row := range mouseRows {
		width := 0
		for i, item := range row {
			if i > 0 {
				width += keyGap
			}
			width += item.Width
		}
		if width > contentWidth {
			contentWidth = width
		}
		if children > 0 {
			contentHeight += groupGap
		}
		contentHeight += effectSize
		children++
	}
	return overlayView{
		Groups:    groups,
		MouseRows: mouseRows,
		Width:     contentWidth + overlayPadH*2 + surfacePad*2,
		Height:    contentHeight + overlayPadV*2 + surfacePad*2,
	}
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

func buildMouseRows(snap presentation.Snapshot, now time.Time) [][]mouseItem {
	var items []mouseItem
	for _, effect := range snap.Effects {
		items = append(items, mouseItem{
			Kind:     effectClick,
			Button:   effect.Button,
			Pressed:  effect.Pressed,
			Progress: effect.Progress(now),
			Width:    effectSize,
		})
	}
	if snap.Scroll != nil {
		items = append(items, mouseItem{
			Kind:      effectScroll,
			Axis:      snap.Scroll.Axis,
			Direction: snap.Scroll.Direction,
			Width:     scrollItemWidth,
		})
	}
	var rows [][]mouseItem
	var row []mouseItem
	rowWidth := 0
	for _, item := range items {
		add := item.Width
		if len(row) > 0 {
			add += keyGap
		}
		if len(row) > 0 && rowWidth+add > overlayMaxWidth {
			rows = append(rows, row)
			row = nil
			rowWidth = 0
			add = item.Width
		}
		row = append(row, item)
		rowWidth += add
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	return rows
}
