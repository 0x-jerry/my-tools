//go:build windows

package windows

import (
	"errors"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"my-tools/tools/selection-toolbar/selection/placement"
)

// captureRequest is one attempt to read the selection. A mouse gesture knows
// where it happened; the global shortcut does not, so the readers that need a
// point are skipped for it. reply answers an explicit request instead of
// emitting the text as a trigger.
type captureResult struct {
	text      string
	bounds    placement.Rect
	hasBounds bool
}

type captureRequest struct {
	point    point
	start    point
	hasPoint bool
	hasStart bool
	reason   string
	at       time.Time
	reply    func(captureResult)
}

const (
	// dedupeWindow drops an immediate repeat of the text just emitted: a drag
	// reports itself through both the mouse hook and a selection-changed event.
	dedupeWindow = 800 * time.Millisecond
	// emitWindow keeps the UI we just showed from summoning the next capture.
	emitWindow = 600 * time.Millisecond
)

// The tier names appear in the log, so a machine that reads nothing can be
// traced to the reader that should have handled it.
const (
	tierFocus    = "uia-focus"
	tierAncestor = "uia-ancestor"
	tierPoint    = "uia-point"
	tierEdit     = "win32-edit"
	tierAccess   = "msaa"
)

// What asked for the read. The log prints it, and only a gesture retries: it
// is the one trigger where a lazily enabled provider has just been woken up.
const (
	reasonGesture  = "gesture"
	reasonShortcut = "shortcut"
)

// explicit reports a request the user asked for with the shortcut, which the
// guards that keep the automatic triggers quiet must not drop.
func (r captureRequest) explicit() bool { return r.reason == reasonShortcut }

// admit applies the suppression the automatic triggers need. An explicit
// request skips it: the user pressed the shortcut and expects an answer.
func admit(req captureRequest, now time.Time) bool {
	return req.explicit() || !suppressed(now)
}

// ReadSelection reads the selection now, for the global shortcut, which
// arrives with no gesture behind it. The read runs on the worker, which owns
// the automation object; onText is not called when nothing is selected.
func ReadSelection(onText func(string, placement.Rect, bool)) {
	if onText == nil {
		log.Printf("selection: ReadSelection ignored with nil callback")
		return
	}
	log.Printf("selection: ReadSelection requested")
	requestCapture(captureRequest{
		reason: reasonShortcut,
		at:     time.Now(),
		reply: func(result captureResult) {
			onText(result.text, result.bounds, result.hasBounds)
		},
	})
}

// suppressUntil is a deadline in Unix nanoseconds read by the worker.
var suppressUntil atomic.Int64

func suppressFor(d time.Duration) {
	until := time.Now().Add(d).UnixNano()
	for {
		cur := suppressUntil.Load()
		if cur >= until || suppressUntil.CompareAndSwap(cur, until) {
			return
		}
	}
}

func suppressed(now time.Time) bool { return now.UnixNano() < suppressUntil.Load() }

// normalizeSelection is the text the toolbar receives. UI Automation reports
// line breaks as "\r" and some providers pad with NULs.
func normalizeSelection(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.ReplaceAll(s, "\x00", "")
	return strings.TrimSpace(s)
}

// gate decides whether a freshly read selection should be shown.
type gate struct {
	mu   sync.Mutex
	last string
	at   time.Time
}

// Allow reports whether text should be emitted now, remembering it when it
// should. The zero gate allows the first text.
func (g *gate) Allow(text string, now time.Time) bool {
	if text == "" {
		return false
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if text == g.last && now.Sub(g.at) < dedupeWindow {
		return false
	}
	g.last, g.at = text, now
	return true
}

// selectionTier is one way of reading the selection, named for the log.
type selectionTier struct {
	name string
	read func() (captureResult, error)
}

// firstSelection returns the first tier that reads something, in order. It
// reports errNoTextPattern only when every tier said that, so the worker can
// still retry a provider that is still building its tree.
func firstSelection(tiers []selectionTier) (captureResult, string, error) {
	var lastErr error
	noPattern := len(tiers) > 0

	for _, t := range tiers {
		logVerbosef("tier=%s begin", t.name)
		result, e := t.read()
		logVerbosef("tier=%s done len=%d err=%v", t.name, len(result.text), e)
		if e != nil {
			if e != errNoTextPattern {
				noPattern = false
			}
			lastErr = e
			continue
		}
		noPattern = false
		if s := normalizeSelection(result.text); s != "" {
			result.text = s
			return result, t.name, nil
		}
	}

	if noPattern {
		return captureResult{}, "", errNoTextPattern
	}
	if lastErr != nil {
		return captureResult{}, "", lastErr
	}
	return captureResult{}, "", errNoSelection
}

// readSelectionAt reads the selection through every reader that can see it,
// in order of decreasing reliability.
func readSelectionAt(req captureRequest) (captureResult, string, error) {
	if !initAutomation() {
		return captureResult{}, "", errors.New("UI Automation unavailable")
	}

	tiers := []selectionTier{
		{name: tierFocus, read: readFocusedSelection},
		{name: tierAncestor, read: readAncestorSelection},
	}
	if req.hasPoint {
		p := req.point
		tiers = append(tiers, selectionTier{name: tierPoint, read: func() (captureResult, error) {
			return readPointSelection(p)
		}})
	}
	tiers = append(tiers,
		selectionTier{name: tierEdit, read: readEditSelection},
		selectionTier{name: tierAccess, read: readAccessibleSelection},
	)
	return firstSelection(tiers)
}
