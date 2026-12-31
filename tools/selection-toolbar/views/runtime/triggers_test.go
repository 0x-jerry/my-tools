package runtime

import (
	"testing"
	"time"

	"my-tools/tools/selection-toolbar/selection"
)

func TestRuntimeOnDemandTriggersLifecycle(t *testing.T) {
	r, ctrl, p, _ := newRuntimeTest(t)
	if !p.mouseHook || !p.gesture {
		t.Fatalf("default auto trigger: hook=%v gesture=%v", p.mouseHook, p.gesture)
	}

	ctrl.SetAutoTrigger(false)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if p.mouseHook || p.gesture {
		t.Fatalf("disabled auto trigger kept listeners: hook=%v gesture=%v", p.mouseHook, p.gesture)
	}

	ctrl.SetAutoTrigger(true)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if !p.mouseHook || !p.gesture {
		t.Fatalf("auto trigger on did not arm listeners: hook=%v gesture=%v", p.mouseHook, p.gesture)
	}
	p.emitSelection("visible")
	if !p.win.IsVisible() || !p.mouseHook {
		t.Fatalf("selection did not show with hook: visible=%v hook=%v", p.win.IsVisible(), p.mouseHook)
	}
	if p.win.contains {
		t.Fatal("unexpected window hit")
	}
	p.win.contains = false
	p.releaseFn(selection.MouseRelease{X: 1, Y: 1, At: time.Now().Add(time.Second)})
	if p.win.IsVisible() {
		t.Fatal("outside release did not hide toolbar")
	}

	ctrl.SetAutoTrigger(false)
	if err := ctrl.Save(); err != nil {
		t.Fatal(err)
	}
	if p.win.IsVisible() || p.mouseHook || p.gesture {
		t.Fatalf("auto trigger off left listeners: visible=%v hook=%v gesture=%v",
			p.win.IsVisible(), p.mouseHook, p.gesture)
	}
	_ = r
}
