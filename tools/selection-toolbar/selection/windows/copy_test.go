//go:build windows

package windows

import "testing"

func TestCopyKeyEventsOrder(t *testing.T) {
	events := copyKeyEvents()
	if len(events) != 4 {
		t.Fatalf("events = %d, want 4", len(events))
	}
	wantVK := []uint16{vkControl, vkC, vkC, vkControl}
	wantUp := []bool{false, false, true, true}
	for i, ev := range events {
		if ev.Ki.Vk != wantVK[i] || (ev.Ki.Flags&keyEventKeyUp != 0) != wantUp[i] {
			t.Fatalf("event[%d] = %+v, want vk=%#x up=%v", i, ev.Ki, wantVK[i], wantUp[i])
		}
	}
}

func fakeCopyEnv(t *testing.T, fg uintptr, ours map[uintptr]bool) (*int, *[]uintptr, *bool) {
	t.Helper()
	origSend, origMod, origFg, origFocus, origOwn := sendInputFn, modifiersDownFn, foregroundWindowFn, focusWindowFn, ownedWindowFn
	t.Cleanup(func() {
		sendInputFn, modifiersDownFn, foregroundWindowFn, focusWindowFn, ownedWindowFn = origSend, origMod, origFg, origFocus, origOwn
	})
	sendCalls := 0
	var focuses []uintptr
	mods := false
	sendInputFn = func([]inputEvent) error {
		sendCalls++
		return nil
	}
	modifiersDownFn = func() bool { return mods }
	foregroundWindowFn = func() uintptr { return fg }
	ownedWindowFn = func(h uintptr) bool { return ours[h] }
	focusWindowFn = func(h uintptr) bool {
		focuses = append(focuses, h)
		if ours[h] || h == 0 {
			return false
		}
		fg = h
		return true
	}
	return &sendCalls, &focuses, &mods
}

func TestSendCopyUsesActiveTargetWithoutRefocus(t *testing.T) {
	const app, other uintptr = 100, 200
	sends, focuses, _ := fakeCopyEnv(t, other, map[uintptr]bool{app: false, other: false})
	if err := SendCopy(other); err != nil {
		t.Fatal(err)
	}
	if *sends != 1 || len(*focuses) != 0 {
		t.Fatalf("active target copy: sends=%d focuses=%v", *sends, *focuses)
	}
	if err := SendCopy(app); err == nil {
		t.Fatal("copy should refuse when another window is active")
	}
	if *sends != 1 || len(*focuses) != 0 {
		t.Fatalf("unrelated active window: sends=%d focuses=%v", *sends, *focuses)
	}
}

func TestSendCopyHandsFocusBackFromOwnToolbar(t *testing.T) {
	const app, toolbar uintptr = 100, 300
	sends, focuses, _ := fakeCopyEnv(t, toolbar, map[uintptr]bool{toolbar: true})
	if err := SendCopy(app); err != nil {
		t.Fatal(err)
	}
	if *sends != 1 || len(*focuses) != 1 || (*focuses)[0] != app {
		t.Fatalf("focus handoff: sends=%d focuses=%v", *sends, *focuses)
	}
}

func TestSendCopyRefusesModifiersWithoutFocusChange(t *testing.T) {
	const app, toolbar uintptr = 100, 300
	sends, focuses, mods := fakeCopyEnv(t, toolbar, map[uintptr]bool{toolbar: true})
	*mods = true
	if err := SendCopy(app); err == nil {
		t.Fatal("held modifier should refuse copy")
	}
	if *sends != 0 || len(*focuses) != 0 {
		t.Fatalf("refused copy: sends=%d focuses=%v", *sends, *focuses)
	}
	*mods = false
	if err := SendCopy(0); err == nil {
		t.Fatal("own toolbar with no target should refuse copy")
	}
	if *sends != 0 || len(*focuses) != 0 {
		t.Fatalf("refused copy: sends=%d focuses=%v", *sends, *focuses)
	}
}
