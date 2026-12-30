package icons

import "testing"

func TestMessageSquareMoreDotsAnimateInSequence(t *testing.T) {
	if len(messageSquareMoreDotParts) != 3 {
		t.Fatalf("dot parts = %d, want 3", len(messageSquareMoreDotParts))
	}
	var lastDisappear, firstAppear int64
	for i := range messageSquareMoreDotParts {
		frames := messageSquareMoreDotFrames(i)
		if frames[0].At != 0 || frames[0].Value != 1 {
			t.Fatalf("dot %d starts at %+v", i, frames[0])
		}
		var disappearEnd, appearStart int64
		for _, frame := range frames {
			if frame.Value == 0 {
				if disappearEnd == 0 {
					disappearEnd = int64(frame.At)
				} else {
					appearStart = int64(frame.At)
				}
			}
		}
		if disappearEnd == 0 || appearStart <= disappearEnd {
			t.Fatalf("dot %d frames = %+v", i, frames)
		}
		if i > 0 && disappearEnd <= lastDisappear {
			t.Fatalf("dot %d disappear order out of sequence: %v", i, frames)
		}
		if i > 0 && appearStart <= firstAppear {
			t.Fatalf("dot %d appear order out of sequence: %v", i, frames)
		}
		if i == 0 {
			firstAppear = appearStart
		}
		lastDisappear = disappearEnd
		if frames[len(frames)-1].Value != 1 {
			t.Fatalf("dot %d does not reappear: %+v", i, frames)
		}
	}
	if lastDisappear > firstAppear {
		t.Fatalf("dots reappear before all have disappeared: last disappear %v, first appear %v", lastDisappear, firstAppear)
	}
	if _, ok := CustomAnimationFor(MessageSquareMore); !ok {
		t.Fatal("MessageSquareMore should have a custom animation")
	}
}
