package controller

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestBeginDraftStartsLookupWithoutWriting(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl

	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	saved, err := c.Save()
	if err != nil {
		t.Fatal(err)
	}

	c.debounce = time.Hour
	var notifications atomic.Int32
	c.Watch(func() { notifications.Add(1) })
	c.BeginDraft("banana")
	st := c.State()
	if st.SelectedID != 0 || st.Term != "banana" || st.PreviewStatus != PreviewQuerying || st.AdapterID != en.ID() {
		t.Fatalf("draft state = %#v", st)
	}
	if !c.Dirty() || notifications.Load() != 1 {
		t.Fatalf("dirty=%v notifications=%d", c.Dirty(), notifications.Load())
	}
	entries, err := env.store.List(context.Background(), "")
	if err != nil || len(entries) != 1 || entries[0].ID != saved.ID {
		t.Fatalf("entries changed: %#v, %v", entries, err)
	}

	c.BeginDraft("")
	st = c.State()
	if st.Term != "" || st.PreviewStatus != PreviewIdle || c.Dirty() {
		t.Fatalf("empty draft state = %#v dirty=%v", st, c.Dirty())
	}
}

func TestBeginDraftCancelsPreviousLookup(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	c.debounce = 40 * time.Millisecond

	c.BeginDraft("first")
	c.BeginDraft("second")
	st := waitState(t, c, func(s State) bool {
		return s.PreviewStatus == PreviewSuccess && s.Preview.Term == "second"
	})
	if st.Preview.Term != "second" || en.calls.Load() != 1 {
		t.Fatalf("state=%#v calls=%d", st, en.calls.Load())
	}
}
