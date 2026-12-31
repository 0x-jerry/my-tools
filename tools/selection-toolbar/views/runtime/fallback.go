package runtime

import (
	"log"
	"strings"
	"time"

	"github.com/egoist/mygo/transfer"

	"my-tools/tools/selection-toolbar/selection"
)

const (
	fallbackPoll         = 25 * time.Millisecond
	fallbackModifierWait = 300 * time.Millisecond
	fallbackCopyWait     = 500 * time.Millisecond
	fallbackDedupe       = 800 * time.Millisecond
)

type fallbackPhase int

const (
	fallbackIdle fallbackPhase = iota
	fallbackWaitModifiers
	fallbackWaitClipboard
)

type fallbackState struct {
	phase    fallbackPhase
	miss     selection.Miss
	snapshot transfer.Data
	sendSeq  uint32
	deadline time.Time
	cancel   func()
}

func (r *Runtime) onMiss(miss selection.Miss) {
	if r.stopped.Load() || r.fallback.phase != fallbackIdle {
		return
	}
	settings := r.ctrl.Settings()
	if !settings.AutoTrigger {
		return
	}
	if len(r.displayItems(settings)) == 0 {
		return
	}
	if len(settings.FallbackWhitelist) > 0 && !settings.FallbackAllowed(r.platform.TargetProcessName(miss.Target)) {
		return
	}
	r.fallback = fallbackState{
		phase:    fallbackWaitModifiers,
		miss:     miss,
		deadline: time.Now().Add(fallbackModifierWait),
	}
	if r.platform.ModifiersDown() {
		r.scheduleFallbackPoll()
		return
	}
	r.beginFallbackCopy()
}

func (r *Runtime) beginFallbackCopy() {
	seq := r.platform.ClipboardSequence()
	snapshot, err := r.platform.ClipboardSnapshot()
	if err != nil {
		log.Printf("selection-toolbar: clipboard fallback snapshot failed: %v", err)
		r.clearFallback()
		return
	}
	if r.platform.ClipboardSequence() != seq {
		log.Printf("selection-toolbar: clipboard changed during snapshot, fallback skipped")
		r.clearFallback()
		return
	}
	if err := r.platform.SendCopy(r.fallback.miss.Target); err != nil {
		log.Printf("selection-toolbar: clipboard fallback copy failed: %v", err)
		r.clearFallback()
		return
	}
	r.fallback.phase = fallbackWaitClipboard
	r.fallback.snapshot = snapshot
	r.fallback.sendSeq = seq
	r.fallback.deadline = time.Now().Add(fallbackCopyWait)
	r.scheduleFallbackPoll()
}

func (r *Runtime) scheduleFallbackPoll() {
	if r.fallback.cancel != nil {
		r.fallback.cancel()
		r.fallback.cancel = nil
	}
	after := r.after
	if after == nil {
		after = func(d time.Duration, fn func()) func() {
			t := time.AfterFunc(d, fn)
			return func() { t.Stop() }
		}
	}
	r.fallback.cancel = after(fallbackPoll, func() {
		r.platform.Post(r.pollFallback)
	})
}

func (r *Runtime) pollFallback() {
	if r.stopped.Load() || r.fallback.phase == fallbackIdle {
		return
	}
	switch r.fallback.phase {
	case fallbackWaitModifiers:
		if r.platform.ModifiersDown() {
			if !time.Now().Before(r.fallback.deadline) {
				r.clearFallback()
				return
			}
			r.scheduleFallbackPoll()
			return
		}
		r.beginFallbackCopy()
	case fallbackWaitClipboard:
		r.pollCopiedClipboard()
	}
}

func (r *Runtime) pollCopiedClipboard() {
	seq := r.platform.ClipboardSequence()
	if seq == r.fallback.sendSeq {
		if !time.Now().Before(r.fallback.deadline) {
			r.clearFallback()
			return
		}
		r.scheduleFallbackPoll()
		return
	}

	text := strings.TrimSpace(r.platform.ReadClipboard())
	if r.platform.ClipboardSequence() != seq {
		if !time.Now().Before(r.fallback.deadline) {
			r.clearFallback()
			return
		}
		r.scheduleFallbackPoll()
		return
	}

	miss := r.fallback.miss
	if err := r.platform.RestoreClipboard(r.fallback.snapshot); err != nil {
		log.Printf("selection-toolbar: clipboard fallback restore failed: %v", err)
	}
	r.clearFallback()

	if text == "" {
		return
	}
	now := time.Now()
	if r.lastFallback.matches(text) && now.Sub(r.lastFallbackAt) < fallbackDedupe {
		return
	}
	r.lastFallback = digestClipboard(text)
	r.lastFallbackAt = now
	r.showSelectionInactive(selection.Selection{Text: text, Bounds: miss.Bounds, HasBounds: miss.HasBounds})
}

func (r *Runtime) clearFallback() {
	if r.fallback.cancel != nil {
		r.fallback.cancel()
	}
	r.fallback = fallbackState{}
}

func (r *Runtime) stopFallback() {
	fb := r.fallback
	if fb.phase == fallbackIdle {
		return
	}
	if fb.cancel != nil {
		fb.cancel()
	}
	r.fallback = fallbackState{}
	if fb.phase == fallbackWaitClipboard && r.platform.ClipboardSequence() != fb.sendSeq {
		if err := r.platform.RestoreClipboard(fb.snapshot); err != nil {
			log.Printf("selection-toolbar: clipboard fallback restore on stop failed: %v", err)
		}
	}
}
