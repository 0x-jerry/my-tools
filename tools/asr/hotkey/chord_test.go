package hotkey

import "testing"

func TestParseAndFormat(t *testing.T) {
	c, err := Parse("shift+ctrl+space")
	if err != nil {
		t.Fatal(err)
	}
	if c.Modifiers != Ctrl|Shift || c.Key != 0x20 || c.String() != "Ctrl+Shift+Space" {
		t.Fatalf("chord = %+v / %q", c, c.String())
	}
	if _, err := Parse("Ctrl+Alt"); err == nil {
		t.Fatal("modifier-only shortcut accepted")
	}
	if _, err := Parse("Space"); err == nil {
		t.Fatal("modifier-less shortcut accepted")
	}
	if _, err := Parse("Ctrl+Alt+Space+A"); err == nil {
		t.Fatal("two keys accepted")
	}
	if _, err := Parse("Win+Space"); err == nil {
		t.Fatal("Win shortcut accepted")
	}
}
