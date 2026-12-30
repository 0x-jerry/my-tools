package icons

import "testing"

func TestNotebookPenWritesZigzagRowsThenRestores(t *testing.T) {
	xFrames, yFrames := notebookPenFrames()
	if len(xFrames) != len(yFrames) || len(xFrames) != 6 {
		t.Fatalf("frames = %d x, %d y", len(xFrames), len(yFrames))
	}
	wantX := []float32{0, -5, -1, -5, 0, 0}
	wantY := []float32{0, 2, 4, 6, 6, 0}
	for i := range xFrames {
		if xFrames[i].Value != wantX[i] || yFrames[i].Value != wantY[i] {
			t.Fatalf("move %d = (%v, %v), want (%v, %v)", i, xFrames[i].Value, yFrames[i].Value, wantX[i], wantY[i])
		}
		if xFrames[i].At != yFrames[i].At {
			t.Fatalf("move %d timings differ: %v vs %v", i, xFrames[i].At, yFrames[i].At)
		}
		if i > 0 && xFrames[i].At <= xFrames[i-1].At {
			t.Fatalf("frame times not increasing: %+v", xFrames)
		}
	}
	for _, stroke := range [][2]int{{1, 2}, {3, 4}} {
		from, to := stroke[0], stroke[1]
		if xFrames[from].Value >= xFrames[to].Value {
			t.Fatalf("stroke %d not left-to-right: %+v -> %+v", stroke, xFrames[from], xFrames[to])
		}
	}
	for _, move := range [][2]int{{0, 1}, {2, 3}} {
		from, to := move[0], move[1]
		if xFrames[from].Value <= xFrames[to].Value || yFrames[from].Value >= yFrames[to].Value {
			t.Fatalf("move %d not down-left: %+v -> %+v", move, xFrames[from], xFrames[to])
		}
	}
	if yFrames[2].Value >= yFrames[4].Value {
		t.Fatal("rows do not progress top to bottom")
	}
	if xFrames[4].Value != xFrames[5].Value || yFrames[4].Value <= yFrames[5].Value {
		t.Fatal("pen did not restore upward on the right")
	}
	if _, ok := CustomAnimationFor(NotebookPen); !ok {
		t.Fatal("NotebookPen should have a custom animation")
	}
}
