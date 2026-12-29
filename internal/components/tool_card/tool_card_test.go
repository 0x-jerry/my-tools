package toolcard

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/theme"
)

func TestToolGridFitsThreeColumnsAtMinimumWidth(t *testing.T) {
	view := func() {
		ui.Themed(theme.LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			ToolGrid(func() {
				for _, name := range []string{"card-a", "card-b", "card-c"} {
					ui.Box().Label(name).Style(style.Of(style.Width(style.Fill), style.Height(40))).Children(func() {
						ui.Text(name)
					})
				}
			})
		})
	}
	tt := ui.NewTester(view, 926, 500)
	rects := make([]ui.Rect, 3)
	for i, name := range []string{"card-a", "card-b", "card-c"} {
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("%s not found", name)
		}
		rects[i] = r
	}
	if rects[0].Y != rects[1].Y || rects[1].Y != rects[2].Y {
		t.Fatalf("cards not on one row: %+v", rects)
	}
	if rects[0].W < 280 || rects[0].W > 301 {
		t.Fatalf("card width = %v, want grid column width", rects[0].W)
	}
	if rects[2].X+rects[2].W < 925 {
		t.Fatalf("grid does not fill width: last card ends at %v", rects[2].X+rects[2].W)
	}
}
