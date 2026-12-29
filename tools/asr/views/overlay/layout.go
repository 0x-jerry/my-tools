package overlay

import "math"

const (
	overlayWideWidth       = 600
	overlayCompactWidth    = 340
	overlayScreenMarginX   = 24
	overlayBottomMargin    = 72
	overlayPadX            = 18
	overlayPadY            = 14
	overlayIconSize        = 34
	overlayIconGap         = 12
	overlayLineGap         = 2
	overlayContentMaxLines = 6
	overlayErrorMaxLines   = 3
	overlayContentFontSize = 13.0
	overlayContentLine     = overlayContentFontSize * 1.5
	overlaySmallFontSize   = 11.5
	overlaySmallLine       = overlaySmallFontSize * 1.45
	overlayStrongFontSize  = 12.5
	overlayStrongLine      = overlayStrongFontSize * 1.35
)

func overlayWindowSize(view ViewState, workWidth int) (int, int) {
	width := overlayCompactWidth
	if overlayIsWide(view) {
		width = overlayWideWidth
	}
	if workWidth > 0 {
		maxWidth := workWidth - 2*overlayScreenMarginX
		if maxWidth < 200 {
			maxWidth = workWidth
		}
		if maxWidth > 0 && width > maxWidth {
			width = maxWidth
		}
	}
	textWidth := float32(width - 2*overlayPadX - overlayIconSize - overlayIconGap - 10)
	rightHeight := float32(overlayStrongLine)
	switch view.Stage {
	case StageRecording, StageTranscribing:
		if view.Text != "" {
			rightHeight += overlayLineGap + clampedTextHeight(view.Text, overlayContentFontSize, overlayContentLine, textWidth, overlayContentMaxLines)
		}
	case StageInjecting:
		if view.Text != "" {
			rightHeight += overlayLineGap + clampedTextHeight(view.Text, overlayContentFontSize, overlayContentLine, textWidth, overlayContentMaxLines)
		}
	case StageResult:
		rightHeight = 0
		if view.Message == "target-changed" {
			rightHeight = overlaySmallLine + overlayLineGap
		}
		if view.Text != "" {
			rightHeight += clampedTextHeight(view.Text, overlayContentFontSize, overlayContentLine, textWidth, overlayContentMaxLines)
		}
		if rightHeight == 0 {
			rightHeight = overlayStrongLine
		}
	case StageError:
		if view.Text != "" {
			rightHeight += overlayLineGap + clampedTextHeight(view.Text, overlayContentFontSize, overlayContentLine, textWidth, 3)
		}
		if view.Message != "" {
			rightHeight += overlayLineGap + clampedTextHeight(view.Message, overlaySmallFontSize, overlaySmallLine, textWidth-42, overlayErrorMaxLines)
		}
	}
	rowHeight := max(float32(overlayIconSize), rightHeight)
	height := float32(2*overlayPadY) + rowHeight + 2
	return width, int(math.Ceil(float64(height)))
}

func overlayIsWide(view ViewState) bool {
	switch view.Stage {
	case StageRecording, StageTranscribing, StageInjecting, StageResult, StageError:
		return view.Text != ""
	}
	return false
}

func clampedTextHeight(text string, fontSize, lineHeight, width float32, maxLines int) float32 {
	lines := max(min(wrapLines(text, fontSize, width), maxLines), 1)
	return float32(lines) * lineHeight
}

func wrapLines(text string, fontSize, width float32) int {
	if text == "" {
		return 1
	}
	lines := 1
	used := float32(0)
	for _, r := range text {
		if r == '\n' {
			lines++
			used = 0
			continue
		}
		charWidth := fontSize * 0.62
		if r > 0x2e7f {
			charWidth = fontSize
		}
		if used > 0 && used+charWidth > width {
			lines++
			used = 0
		}
		used += charWidth
	}
	return lines
}
