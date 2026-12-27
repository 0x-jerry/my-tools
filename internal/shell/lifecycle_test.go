package shell

import (
	"testing"

	"github.com/egoist/mygo"
)

func TestQuitAllowsCleanAndSessionEnding(t *testing.T) {
	s, _ := openShellTester(t)
	ev := &mygo.QuitEvent{SessionEnding: true}
	s.OnBeforeQuit(ev)
	if ev.DefaultPrevented() {
		t.Fatal("session-ending quit was prevented")
	}
	clean := &mygo.QuitEvent{}
	s.OnBeforeQuit(clean)
	if clean.DefaultPrevented() {
		t.Fatal("clean quit was prevented")
	}
}
