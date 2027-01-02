package icons

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestToolIconAnimationsRegistered(t *testing.T) {
	for _, tc := range []struct {
		name string
		svg  *ui.SVG
	}{
		{"keyboard", Keyboard},
		{"languages", Languages},
		{"volume", Volume},
		{"video", Video},
	} {
		if _, ok := CustomAnimationFor(tc.svg); !ok {
			t.Fatalf("%s should have a custom animation", tc.name)
		}
	}
}

func TestKeyboardKeysPressInSequence(t *testing.T) {
	if len(keyboardKeyParts) != len(keyboardKeys) || len(keyboardKeys) != 7 {
		t.Fatalf("key parts = %d, want 7", len(keyboardKeyParts))
	}
	var lastPress int64
	for i := range keyboardKeyParts {
		frames := keyboardKeyFrames(i)
		if frames[0].Value != 0 || frames[len(frames)-1].Value != 0 {
			t.Fatalf("key %d does not start and end at rest: %+v", i, frames)
		}
		var pressAt int64
		for _, frame := range frames {
			if frame.Value == 1 && pressAt == 0 {
				pressAt = int64(frame.At)
			}
		}
		if pressAt == 0 {
			t.Fatalf("key %d never presses: %+v", i, frames)
		}
		if i > 0 && pressAt <= lastPress {
			t.Fatalf("key %d press order out of sequence: %+v", i, frames)
		}
		lastPress = pressAt
	}
}

func TestVolumeWavesDipInSequence(t *testing.T) {
	if len(volumeWaveIcons) != 2 {
		t.Fatalf("wave icons = %d, want 2", len(volumeWaveIcons))
	}
	var lastDip int64
	for i := range volumeWaveIcons {
		frames := volumeWaveFrames(i)
		if frames[0].Value != 1 || frames[len(frames)-1].Value != 1 {
			t.Fatalf("wave %d does not start and end at rest: %+v", i, frames)
		}
		var dipAt int64
		for _, frame := range frames {
			if frame.Value < 1 && dipAt == 0 {
				dipAt = int64(frame.At)
			}
		}
		if dipAt == 0 {
			t.Fatalf("wave %d never dips: %+v", i, frames)
		}
		if i > 0 && dipAt <= lastDip {
			t.Fatalf("wave %d dip order out of sequence: %+v", i, frames)
		}
		lastDip = dipAt
	}
}

func TestVideoRecordDotBlinksTwice(t *testing.T) {
	frames := videoRecordFrames()
	if frames[0].Value != 0 || frames[len(frames)-1].Value != 0 {
		t.Fatalf("record dot does not start and end hidden: %+v", frames)
	}
	var dips, peaks int
	for i, frame := range frames {
		if i > 0 && frame.At <= frames[i-1].At {
			t.Fatalf("frame times not increasing: %+v", frames)
		}
		switch {
		case frame.Value == 1:
			peaks++
		case frame.Value < 1 && frame.Value > 0:
			dips++
		}
	}
	if peaks < 2 || dips < 2 {
		t.Fatalf("record dot blinks = %d peaks, %d dips: %+v", peaks, dips, frames)
	}
}

func TestToolIconAnimationsRunAndSettle(t *testing.T) {
	for _, tc := range []struct {
		name string
		svg  *ui.SVG
	}{
		{"keyboard", Keyboard},
		{"languages", Languages},
		{"volume", Volume},
		{"video", Video},
	} {
		hovered := ui.NewSignal(false)
		animate, ok := CustomAnimationFor(tc.svg)
		if !ok {
			t.Fatalf("%s has no custom animation", tc.name)
		}
		tt := ui.NewTester(func() {
			ui.Row().Label("触发").OnHover(hovered.Set).Style(style.Of(
				style.Width(120),
				style.Height(60),
				style.Align(style.Center),
				style.Justify(style.Center),
			)).Children(func() {
				animate(CustomAnimationProps{Size: 20, Label: "图标", Hovered: hovered.Get})
			})
		}, 160, 100)
		if err := tt.Hover("触发"); err != nil {
			t.Fatalf("%s hover: %v", tc.name, err)
		}
		if !tt.Animating() {
			t.Fatalf("%s hover should animate", tc.name)
		}
		tt.Advance(1200 * time.Millisecond)
		if tt.Animating() || tt.FrameRequested() {
			t.Fatalf("%s animation should settle", tc.name)
		}
	}
}
