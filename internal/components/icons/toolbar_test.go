package icons

import "testing"

func TestToolbarSquaresLiftInSequence(t *testing.T) {
	if len(toolbarSquareParts) != 3 {
		t.Fatalf("square parts = %d, want 3", len(toolbarSquareParts))
	}
	var lastStart int64
	for i := range toolbarSquareParts {
		frames := toolbarSquareFrames(i)
		if frames[0].Value != 0 || frames[len(frames)-1].Value != 0 {
			t.Fatalf("square %d does not start and end at rest: %+v", i, frames)
		}
		var peakAt, peakEnd int64
		for _, frame := range frames {
			if frame.Value == 1 {
				if peakAt == 0 {
					peakAt = int64(frame.At)
				}
				peakEnd = int64(frame.At)
			}
		}
		if peakAt == 0 || peakEnd <= peakAt {
			t.Fatalf("square %d has no lift peak: %+v", i, frames)
		}
		if i > 0 && peakAt <= lastStart {
			t.Fatalf("square %d lift order out of sequence: %v", i, frames)
		}
		lastStart = peakAt
	}
	if _, ok := CustomAnimationFor(Toolbar); !ok {
		t.Fatal("Toolbar should have a custom animation")
	}
}
