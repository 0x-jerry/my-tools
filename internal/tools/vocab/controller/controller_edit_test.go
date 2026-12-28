package controller

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"my-tools/internal/tools/vocab/dictionary"
)

func TestControllerPreviewStatesAndValidation(t *testing.T) {
	en, zh := makeAdapters()
	en.lookup = func(ctx context.Context, term string) (dictionary.Result, error) {
		switch term {
		case "missing":
			return dictionary.Result{}, dictionary.ErrNotFound
		case "broken":
			return dictionary.Result{}, errors.New("network down")
		default:
			return ResultFor(term, en.ID()), nil
		}
	}
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	c.SetTerm("missing")
	st := waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewNotFound })
	if len(st.Preview.Definitions) != 0 || st.CanSave || !c.Dirty() {
		t.Fatalf("notfound state = %#v", st)
	}
	c.SetTerm("broken")
	st = waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewError })
	if !strings.Contains(st.PreviewError, en.Name()) || !strings.Contains(st.PreviewError, "network down") {
		t.Fatalf("error = %q", st.PreviewError)
	}
	if len(st.Preview.Definitions) != 0 || st.CanSave {
		t.Fatalf("error state = %#v", st)
	}
	callsBefore := en.calls.Load()
	c.SetTerm("   ")
	st = waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewIdle })
	if st.CanRequery || st.CanSave || st.Term != "   " {
		t.Fatalf("empty term state = %#v", st)
	}
	c.SetTerm(strings.Repeat("龘", 201))
	st = waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewError })
	if !strings.Contains(st.PreviewError, "200") || st.CanRequery || st.CanSave {
		t.Fatalf("long term state = %#v", st)
	}
	if en.calls.Load() != callsBefore {
		t.Fatal("invalid terms triggered adapter calls")
	}
	c.SetTerm("ok")
	st = waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if !st.CanSave || st.Preview.Term != "ok" {
		t.Fatalf("success state = %#v", st)
	}
}

func TestControllerSaveCancelUpdateDelete(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	ctx := context.Background()

	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	saved, err := c.Save()
	if err != nil {
		t.Fatal(err)
	}
	if saved.ID == 0 || saved.Term != "apple" || !c.State().CanDelete || c.Dirty() || c.State().CanSave {
		t.Fatalf("saved=%#v state=%#v dirty=%v", saved, c.State(), c.Dirty())
	}
	entries, err := env.store.List(ctx, "")
	if err != nil || len(entries) != 1 || entries[0].Term != "apple" {
		t.Fatalf("entries = %#v err=%v", entries, err)
	}

	// Edit, then cancel: baseline restored, DB unchanged.
	c.SetTerm("apply")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess && s.Preview.Term == "apply" })
	if !c.Dirty() || !c.State().CanSave {
		t.Fatalf("edited state not saveable: %#v", c.State())
	}
	c.CancelEdit()
	st := c.State()
	if c.Dirty() || st.Term != "apple" || st.Preview.Term != "apple" || st.Preview.Definitions[0].Meaning != ResultFor("apple", en.ID()).Definitions[0].Meaning {
		t.Fatalf("after cancel = %#v dirty=%v", st, c.Dirty())
	}
	got, err := env.store.Get(ctx, saved.ID)
	if err != nil || got.Term != "apple" || got.UpdatedAt != saved.UpdatedAt {
		t.Fatalf("cancel changed DB: %#v %v", got, err)
	}

	// Edit and update: same ID, created_at preserved, updated_at advances.
	env.Advance(time.Hour)
	c.SetTerm("apply")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess && s.Preview.Term == "apply" })
	updated, err := c.Save()
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != saved.ID || updated.Term != "apply" {
		t.Fatalf("updated = %#v", updated)
	}
	if !updated.CreatedAt.Equal(saved.CreatedAt) || !updated.UpdatedAt.After(saved.UpdatedAt) {
		t.Fatalf("timestamps old=%v new=%v", saved, updated)
	}
	if c.Dirty() {
		t.Fatal("dirty after update")
	}

	// Save another entry, then delete the selected one.
	env.Advance(time.Hour)
	c.NewDraft()
	c.SetTerm("banana")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess && s.Preview.Term == "banana" })
	banana, err := c.Save()
	if err != nil {
		t.Fatal(err)
	}
	if err := c.SelectEntry(updated.ID); err != nil {
		t.Fatal(err)
	}
	if !c.State().CanDelete {
		t.Fatalf("selected state = %#v", c.State())
	}
	if err := c.DeleteSelected(); err != nil {
		t.Fatal(err)
	}
	st = c.State()
	if st.SelectedID != 0 || st.Term != "" || st.PreviewStatus != PreviewIdle || c.Dirty() || st.CanDelete {
		t.Fatalf("after delete = %#v dirty=%v", st, c.Dirty())
	}
	entries, _ = env.store.List(ctx, "")
	if len(entries) != 1 || entries[0].ID != banana.ID {
		t.Fatalf("entries after delete = %#v", entries)
	}
	if err := c.DeleteSelected(); !errors.Is(err, ErrNotFound) {
		t.Fatalf("second delete err = %v", err)
	}
}

func TestControllerUniqueConflictKeepsForm(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	first, err := c.Save()
	if err != nil {
		t.Fatal(err)
	}
	c.NewDraft()
	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if _, err := c.Save(); !errors.Is(err, ErrTermExists) {
		t.Fatalf("conflict err = %v", err)
	}
	st := c.State()
	if !strings.Contains(st.Message, "该词已存在") || st.Term != "apple" || st.PreviewStatus != PreviewSuccess || st.SelectedID != 0 {
		t.Fatalf("form not kept: %#v", st)
	}
	entries, _ := env.store.List(context.Background(), "")
	if len(entries) != 1 || entries[0].ID != first.ID {
		t.Fatalf("entries after conflict = %#v", entries)
	}
	got, err := env.store.Get(context.Background(), first.ID)
	if err != nil || got.Term != "apple" || got.UpdatedAt != first.UpdatedAt {
		t.Fatalf("original overwritten: %#v %v", got, err)
	}
}

func TestControllerSearchAndSaveClearsFilter(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if _, err := c.Save(); err != nil {
		t.Fatal(err)
	}
	c.NewDraft()
	c.SetTerm("banana")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if _, err := c.Save(); err != nil {
		t.Fatal(err)
	}

	c.SetQuery("apple")
	st := c.State()
	if st.Query != "apple" || len(st.Entries) != 1 || st.Entries[0].Term != "apple" {
		t.Fatalf("search state = %#v", st)
	}
	// Selecting the same row does not reset edits.
	if err := c.SelectEntry(st.Entries[0].ID); err != nil {
		t.Fatal(err)
	}
	c.SetTerm("pear")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess && s.Preview.Term == "pear" })
	if err := c.SelectEntry(st.Entries[0].ID); err != nil {
		t.Fatal(err)
	}
	if c.State().Term != "pear" {
		t.Fatalf("same-row selection reset form: %#v", c.State())
	}
	if _, err := c.Save(); err != nil {
		t.Fatal(err)
	}
	// The updated entry no longer matches "apple", so the search clears.
	st = c.State()
	if st.Query != "" || len(st.Entries) != 2 || st.SelectedID == 0 {
		t.Fatalf("after filtered update save = %#v", st)
	}
}

func TestControllerDirtyTransitionsAndWatchCleanup(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	if c.Dirty() {
		t.Fatal("new controller dirty")
	}
	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if !c.Dirty() {
		t.Fatal("new draft with preview not dirty")
	}
	c.CancelEdit()
	if c.Dirty() || c.State().Term != "" || c.State().PreviewStatus != PreviewIdle {
		t.Fatalf("cancel new draft = %#v", c.State())
	}

	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if _, err := c.Save(); err != nil {
		t.Fatal(err)
	}
	if c.Dirty() {
		t.Fatal("saved state dirty")
	}
	en.lookup = func(ctx context.Context, term string) (dictionary.Result, error) {
		res := ResultFor(term, en.ID())
		res.Definitions[0].Meaning = "changed meaning"
		return res, nil
	}
	c.Requery()
	st := waitState(t, c, func(s State) bool {
		return s.PreviewStatus == PreviewSuccess && s.Preview.Definitions[0].Meaning == "changed meaning"
	})
	if !c.Dirty() || !st.CanSave {
		t.Fatalf("changed requery not dirty/saveable: %#v dirty=%v", st, c.Dirty())
	}
	c.CancelEdit()
	if c.Dirty() || c.State().Preview.Definitions[0].Meaning != "cambridge-en-zh meaning of apple" {
		t.Fatalf("cancel after requery = %#v", c.State())
	}

	var notifications atomic.Int32
	unwatch := c.Watch(func() { notifications.Add(1) })
	c.SetQuery("a")
	if notifications.Load() != 1 {
		t.Fatalf("SetQuery notifications = %d", notifications.Load())
	}
	unwatch()
	c.SetQuery("")
	if notifications.Load() != 1 {
		t.Fatal("unwatched callback still ran")
	}
}
