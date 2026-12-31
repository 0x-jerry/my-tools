package overlay

import (
	"strconv"

	"my-tools/internal/components/inputvisual"
	"my-tools/tools/input-visualizer/input"
	"my-tools/tools/input-visualizer/locales"
)

func labelText(m locales.Messages, l input.KeyLabel) string {
	if l.Text != "" {
		return l.Text
	}
	return specialText(m, l.Special)
}

func specialText(m locales.Messages, s input.SpecialKey) string {
	switch s {
	case input.SpecialCtrlLeft, input.SpecialCtrlRight:
		return m.IvKeyCtrl()
	case input.SpecialAltLeft, input.SpecialAltRight:
		return m.IvKeyAlt()
	case input.SpecialShiftLeft, input.SpecialShiftRight:
		return m.IvKeyShift()
	case input.SpecialWinLeft, input.SpecialWinRight:
		return m.IvKeyWin()
	case input.SpecialEscape:
		return m.IvKeyEsc()
	case input.SpecialTab:
		return m.IvKeyTab()
	case input.SpecialEnter:
		return m.IvKeyEnter()
	case input.SpecialBackspace:
		return m.IvKeyBackspace()
	case input.SpecialSpace:
		return m.IvKeySpace()
	case input.SpecialCapsLock:
		return m.IvKeyCapsLock()
	case input.SpecialUp:
		return m.IvKeyUp()
	case input.SpecialDown:
		return m.IvKeyDown()
	case input.SpecialLeft:
		return m.IvKeyLeft()
	case input.SpecialRight:
		return m.IvKeyRight()
	case input.SpecialInsert:
		return m.IvKeyInsert()
	case input.SpecialDelete:
		return m.IvKeyDelete()
	case input.SpecialHome:
		return m.IvKeyHome()
	case input.SpecialEnd:
		return m.IvKeyEnd()
	case input.SpecialPageUp:
		return m.IvKeyPageUp()
	case input.SpecialPageDown:
		return m.IvKeyPageDown()
	case input.SpecialPrintScreen:
		return m.IvKeyPrintScreen()
	case input.SpecialPause:
		return m.IvKeyPause()
	case input.SpecialMenu:
		return m.IvKeyMenu()
	case input.SpecialNumLock:
		return m.IvKeyNumLock()
	case input.SpecialScrollLock:
		return m.IvKeyScrollLock()
	case input.SpecialNumpad0, input.SpecialNumpad1, input.SpecialNumpad2, input.SpecialNumpad3,
		input.SpecialNumpad4, input.SpecialNumpad5, input.SpecialNumpad6, input.SpecialNumpad7,
		input.SpecialNumpad8, input.SpecialNumpad9:
		return m.IvKeyNumpad(strconv.Itoa(int(s - input.SpecialNumpad0)))
	case input.SpecialNumpadMultiply:
		return m.IvKeyNumpadMultiply()
	case input.SpecialNumpadPlus:
		return m.IvKeyNumpadPlus()
	case input.SpecialNumpadMinus:
		return m.IvKeyNumpadMinus()
	case input.SpecialNumpadDot:
		return m.IvKeyNumpadDot()
	case input.SpecialNumpadDivide:
		return m.IvKeyNumpadDivide()
	case input.SpecialNumpadEnter:
		return m.IvKeyNumpadEnter()
	case input.SpecialF1, input.SpecialF2, input.SpecialF3, input.SpecialF4,
		input.SpecialF5, input.SpecialF6, input.SpecialF7, input.SpecialF8,
		input.SpecialF9, input.SpecialF10, input.SpecialF11, input.SpecialF12,
		input.SpecialF13, input.SpecialF14, input.SpecialF15, input.SpecialF16,
		input.SpecialF17, input.SpecialF18, input.SpecialF19, input.SpecialF20,
		input.SpecialF21, input.SpecialF22, input.SpecialF23, input.SpecialF24:
		return m.IvKeyF(strconv.Itoa(int(s - input.SpecialF1 + 1)))
	}
	return m.IvKeyUnknown()
}

func mouseLabel(m locales.Messages, state inputvisual.MouseIconState) string {
	if state.Scrolling {
		switch state.Scroll {
		case inputvisual.ScrollUp:
			return m.IvScrollUp()
		case inputvisual.ScrollDown:
			return m.IvScrollDown()
		case inputvisual.ScrollLeft:
			return m.IvScrollLeft()
		default:
			return m.IvScrollRight()
		}
	}
	if state.Left {
		return m.IvMouseLeft()
	}
	if state.Right {
		return m.IvMouseRight()
	}
	if state.Middle {
		return m.IvMouseMiddle()
	}
	return m.IvMouseIdle()
}
