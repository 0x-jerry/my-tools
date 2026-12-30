package icons

import "testing"

func TestTextCursorSweepsLeftAndRightTwice(t *testing.T) {
	frames := textCursorFrames()
	want := []float32{0, -3, -3, 3, -3, -3, 0}
	if len(frames) != len(want) {
		t.Fatalf("frames = %+v", frames)
	}
	for i, frame := range frames {
		if frame.Value != want[i] {
			t.Fatalf("frame %d value = %v, want %v", i, frame.Value, want[i])
		}
		if i > 0 && frame.At <= frames[i-1].At {
			t.Fatalf("frame times not increasing: %+v", frames)
		}
	}
	if frames[3].At-frames[2].At >= frames[2].At-frames[1].At {
		t.Fatalf("fast sweep should be shorter than the first hold: %+v", frames)
	}
	if _, ok := CustomAnimationFor(TextCursor); !ok {
		t.Fatal("TextCursor should have a custom animation")
	}
}
