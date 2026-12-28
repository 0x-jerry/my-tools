//go:build windows

package windows

import (
	"errors"
	"fmt"
	"log"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"my-tools/tools/selection-toolbar/selection/placement"
)

const (
	uiaTextPatternID = 10014

	uiaControlTypePropertyID = 30003
	uiaNamePropertyID        = 30005
	uiaClassNamePropertyID   = 30012

	vtBSTR = 8
)

// IUnknown, at the head of every vtable we call by index.
const iUnknownRelease = 2

// IUIAutomation vtable indices, from uiautomationclient.h.
//
// ElementFromPoint (7) is deliberately absent: it crashed inside
// UIAutomationCore in this app, so a point is resolved to a window and then
// to an element with ElementFromHandle, which does no hit-testing of its own.
const (
	automationElementFromHandle           = 6
	automationGetFocusedElement           = 8
	automationGetControlViewWalker        = 14
	automationAddFocusChangedEventHandler = 39
)

// IUIAutomationElement vtable indices.
const (
	elementGetCurrentPropertyValue = 10
	elementGetCurrentPattern       = 16
	elementGetCurrentProcessId     = 20
	elementGetCurrentClassName     = 30
)

// IUIAutomationTreeWalker vtable indices.
const treeWalkerGetParentElement = 3

// IUIAutomationTextPattern vtable indices.
const textPatternGetSelection = 5

// IUIAutomationTextRange vtable indices.
const textRangeGetText = 12

// IUIAutomationTextRangeArray vtable indices.
const (
	textRangeArrayLength     = 3
	textRangeArrayGetElement = 4
)

// Ancestor walk bounds: a selection lives within a few levels of the element
// that holds it, and a hung provider must not stall the worker.
const (
	maxAncestorDepth = 12
	maxPointDepth    = 6
	ancestorDeadline = 250 * time.Millisecond
	pointDeadline    = 400 * time.Millisecond
)

// errNoTextPattern means the element has no text pattern at all, which is
// what a provider that is still building its tree reports.
var errNoTextPattern = errors.New("element has no text pattern")

// errNoSelection means nothing was selected where the reader looked. It is
// the ordinary outcome of a click, so it is not worth a log line.
var errNoSelection = errors.New("nothing is selected")

type variant struct {
	vt       uint16
	reserved [3]uint16
	value    unsafe.Pointer
	// VARIANT's union is 16 bytes on x64, not one pointer. COM writes the
	// whole 24-byte struct, so a shorter Go type overflows the heap object.
	_ uintptr
}

func variantString(v *variant) string {
	if v.vt != vtBSTR || v.value == nil {
		return ""
	}
	return windows.UTF16PtrToString((*uint16)(v.value))
}

// elementInfo describes an element so a failed read can be traced to the
// control that held focus.
func elementInfo(element unsafe.Pointer) string {
	if element == nil {
		return "element=nil"
	}

	var controlType, name variant
	comCall(element, elementGetCurrentPropertyValue, uiaControlTypePropertyID, uintptr(unsafe.Pointer(&controlType)))
	comCall(element, elementGetCurrentPropertyValue, uiaNamePropertyID, uintptr(unsafe.Pointer(&name)))

	info := fmt.Sprintf("controlType=%d", *(*int32)(unsafe.Pointer(&controlType.value)))
	if s := variantString(&name); s != "" {
		info += fmt.Sprintf(" name=%q", s)
		procVariantClear.Call(uintptr(unsafe.Pointer(&name)))
	}
	if class := elementString(element, elementGetCurrentClassName); class != "" {
		info += fmt.Sprintf(" class=%q", class)
	}
	if pid, err := elementPID(element); err == nil {
		info += fmt.Sprintf(" pid=%d", pid)
	}
	return info
}

// elementString reads one BSTR property of an element.
func elementString(element unsafe.Pointer, index int) string {
	if element == nil {
		return ""
	}
	var bstr unsafe.Pointer
	if hr := comCall(element, index, uintptr(unsafe.Pointer(&bstr))); failed(hr) || bstr == nil {
		return ""
	}
	defer procSysFreeString.Call(uintptr(bstr))
	return windows.UTF16PtrToString((*uint16)(bstr))
}

func elementPID(element unsafe.Pointer) (uint32, error) {
	var pid int32
	if hr := comCall(element, elementGetCurrentProcessId, uintptr(unsafe.Pointer(&pid))); failed(hr) {
		return 0, errors.New("element process id unavailable")
	}
	return uint32(pid), nil
}

func elementOwnedByUs(element unsafe.Pointer) bool {
	pid, err := elementPID(element)
	return err == nil && pid == windows.GetCurrentProcessId()
}

func preview(s string) string {
	r := []rune(s)
	if len(r) > 80 {
		return string(r[:80]) + "…"
	}
	return s
}

// focusedElement is the element UIA considers focused, unless it belongs to
// us: focus can move to our own window between the gesture and the read.
func focusedElement() (unsafe.Pointer, error) {
	var element unsafe.Pointer
	hr := comCall(automation, automationGetFocusedElement, uintptr(unsafe.Pointer(&element)))
	if verboseLog {
		logVerbosef("GetFocusedElement hr=%#x ok=%v %s", uint32(hr), element != nil, elementInfo(element))
	}
	if failed(hr) || element == nil {
		return nil, errNoSelection
	}
	if elementOwnedByUs(element) {
		comCall(element, iUnknownRelease)
		return nil, errNoSelection
	}
	return element, nil
}

// elementFromHandle is the UIA element of a window, whoever owns it.
func elementFromHandle(hwnd uintptr) (unsafe.Pointer, error) {
	if hwnd == 0 {
		return nil, errNoSelection
	}
	var element unsafe.Pointer
	hr := comCall(automation, automationElementFromHandle, hwnd, uintptr(unsafe.Pointer(&element)))
	logVerbosef("ElementFromHandle(%#x) hr=%#x ok=%v", hwnd, uint32(hr), element != nil)
	if failed(hr) || element == nil {
		return nil, errNoSelection
	}
	return element, nil
}

func viewWalker() unsafe.Pointer {
	if controlWalker != nil {
		return controlWalker
	}
	var w unsafe.Pointer
	hr := comCall(automation, automationGetControlViewWalker, uintptr(unsafe.Pointer(&w)))
	if failed(hr) || w == nil {
		logVerbosef("GetControlViewWalker hr=%#x ok=%v", uint32(hr), w != nil)
		return nil
	}
	controlWalker = w
	logVerbosef("control walker ready ptr=%p", w)
	return w
}

func parentElement(element unsafe.Pointer) unsafe.Pointer {
	w := viewWalker()
	if w == nil || element == nil {
		return nil
	}
	var parent unsafe.Pointer
	hr := comCall(w, treeWalkerGetParentElement, uintptr(element), uintptr(unsafe.Pointer(&parent)))
	if failed(hr) {
		logVerbosef("GetParentElement element=%p hr=%#x", element, uint32(hr))
		return nil
	}
	return parent
}

// selectionFromElement reads the selected text of one element through
// IUIAutomationTextPattern. It reports errNoTextPattern when the element has
// no text pattern, which is the usual case for anything that is not text.
func selectionFromElement(element unsafe.Pointer) (captureResult, error) {
	if element == nil {
		return captureResult{}, errNoSelection
	}

	var pattern unsafe.Pointer
	hr := comCall(element, elementGetCurrentPattern, uiaTextPatternID, uintptr(unsafe.Pointer(&pattern)))
	if verboseLog {
		logVerbosef("GetCurrentPattern(%d) hr=%#x ok=%v %s", uiaTextPatternID, uint32(hr), pattern != nil, elementInfo(element))
	}
	if failed(hr) || pattern == nil {
		return captureResult{}, errNoTextPattern
	}
	defer comCall(pattern, iUnknownRelease)

	var ranges unsafe.Pointer
	hr = comCall(pattern, textPatternGetSelection, uintptr(unsafe.Pointer(&ranges)))
	logVerbosef("TextPattern.GetSelection hr=%#x ok=%v", uint32(hr), ranges != nil)
	if failed(hr) || ranges == nil {
		return captureResult{}, errNoSelection
	}
	defer comCall(ranges, iUnknownRelease)

	return textFromRanges(ranges)
}

func textFromRanges(ranges unsafe.Pointer) (captureResult, error) {
	var count int32
	hr := comCall(ranges, textRangeArrayLength, uintptr(unsafe.Pointer(&count)))
	logVerbosef("TextRangeArray.Length hr=%#x count=%d", uint32(hr), count)
	if failed(hr) {
		return captureResult{}, errors.New("selection length failed")
	}

	var text strings.Builder
	var bounds placement.Rect
	hasBounds := false
	for i := int32(0); i < count; i++ {
		var textRange unsafe.Pointer
		hr = comCall(ranges, textRangeArrayGetElement, uintptr(i), uintptr(unsafe.Pointer(&textRange)))
		if failed(hr) || textRange == nil {
			logVerbosef("GetElement(%d) hr=%#x skipped", i, uint32(hr))
			continue
		}

		if s, ok := textOfRange(textRange); ok {
			logVerbosef("GetText(%d) len=%d", i, len(s))
			text.WriteString(s)
		} else {
			logVerbosef("GetText(%d) empty", i)
		}
		if b, ok := boundsOfRange(textRange); ok {
			if hasBounds {
				bounds = unionRect(bounds, b)
			} else {
				bounds, hasBounds = b, true
			}
		}
		comCall(textRange, iUnknownRelease)
	}

	return captureResult{text: text.String(), bounds: bounds, hasBounds: hasBounds}, nil
}

// textOfRange reads the whole text of one range.
func textOfRange(textRange unsafe.Pointer) (string, bool) {
	var bstr unsafe.Pointer
	hr := comCall(textRange, textRangeGetText, ^uintptr(0), uintptr(unsafe.Pointer(&bstr)))
	if failed(hr) || bstr == nil {
		return "", false
	}
	defer procSysFreeString.Call(uintptr(bstr))
	return windows.UTF16PtrToString((*uint16)(bstr)), true
}

// readFocusedSelection is the direct case: the focused control has a text
// pattern and reports its selection.
func readFocusedSelection() (captureResult, error) {
	element, err := focusedElement()
	if err != nil {
		return captureResult{}, err
	}
	defer comCall(element, iUnknownRelease)
	return selectionFromElement(element)
}

// readAncestorSelection walks up from the focused element. It covers the case
// where focus sits on a child while the selection lives in the document above
// it, such as a page inside an iframe.
func readAncestorSelection() (captureResult, error) {
	element, err := focusedElement()
	if err != nil {
		return captureResult{}, err
	}
	parent := parentElement(element)
	comCall(element, iUnknownRelease)
	if parent == nil {
		return captureResult{}, errNoTextPattern
	}
	return walkSelection(parent, maxAncestorDepth, time.Now().Add(ancestorDeadline))
}

// readPointSelection resolves where the gesture ended to a window and reads
// the element of that window. It covers the case the focused element cannot:
// the selection was made somewhere focus is not, such as a page whose address
// bar has focus, or a document pane beside a toolbar.
//
// The window chain is walked deepest first, because the render or edit window
// is where the text lives, and each window's element is tried with its own
// ancestors.
func readPointSelection(p point) (captureResult, error) {
	hwnd := windowFromPoint(p)
	logVerbosef("WindowFromPoint(%d,%d) hwnd=%#x class=%q", p.X, p.Y, hwnd, className(hwnd))

	// One deadline for the whole chain, so a slow provider cannot multiply it.
	deadline := time.Now().Add(pointDeadline)
	for depth := 0; hwnd != 0 && depth < maxWindowChain; depth++ {
		if windowOwnedByUs(hwnd) {
			return captureResult{}, errNoSelection
		}
		element, err := elementFromHandle(hwnd)
		if err == nil {
			result, err := walkSelection(element, maxPointDepth, deadline)
			if err == nil && normalizeSelection(result.text) != "" {
				return result, nil
			}
		}
		hwnd = parentWindow(hwnd)
	}
	return captureResult{}, errNoTextPattern
}

// walkSelection tries an element and its ancestors, taking over the reference.
func walkSelection(element unsafe.Pointer, maxDepth int, deadline time.Time) (captureResult, error) {
	for depth := 0; ; depth++ {
		if element == nil {
			return captureResult{}, errNoTextPattern
		}
		if depth >= maxDepth || time.Now().After(deadline) {
			comCall(element, iUnknownRelease)
			logVerbosef("ancestor walk stopped at depth=%d", depth)
			return captureResult{}, errNoTextPattern
		}
		if elementOwnedByUs(element) {
			comCall(element, iUnknownRelease)
			return captureResult{}, errNoTextPattern
		}

		result, err := selectionFromElement(element)
		if err == nil && normalizeSelection(result.text) != "" {
			logVerbosef("ancestor depth=%d hit", depth)
			comCall(element, iUnknownRelease)
			return result, nil
		}

		parent := parentElement(element)
		comCall(element, iUnknownRelease)
		element = parent
	}
}

// logSelectionResult traces one completed read. The tier names which reader
// answered, so an app that reads nothing shows where to look.
func logSelectionResult(tier, reason, text string) {
	log.Printf("selection: tier=%s reason=%s len=%d", tier, reason, len(text))
	logVerbosef("selection: preview=%q", preview(text))
}
