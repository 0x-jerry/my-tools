//go:build windows

package windows

import (
	"reflect"
	"testing"
)

func TestWindowProcessNameZero(t *testing.T) {
	if got := WindowProcessName(0); got != "" {
		t.Fatalf("zero target = %q", got)
	}
}

func TestProcessBaseName(t *testing.T) {
	cases := map[string]string{
		`C:\Apps\Notepad.EXE`: "notepad.exe",
		`/usr/bin/chrome`:     "chrome",
		"  notepad.exe  ":     "notepad.exe",
		"":                    "",
	}
	for input, want := range cases {
		if got := processBaseName(input); got != want {
			t.Fatalf("processBaseName(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestNormalizeProcessNamesFiltersSortsAndExcludesSelf(t *testing.T) {
	got := normalizeProcessNames([]string{
		"Notepad.EXE", "notepad.exe", "System", "", "chrome.exe", "my-tools.exe", `C:\Apps\Code.exe`,
	}, "MY-TOOLS.EXE")
	want := []string{"chrome.exe", "code.exe", "notepad.exe"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("normalizeProcessNames = %#v, want %#v", got, want)
	}
}
