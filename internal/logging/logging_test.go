package logging

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupAppendsAndRestoresOutput(t *testing.T) {
	dir := t.TempDir()
	restore, err := Setup(dir)
	if err != nil {
		t.Fatal(err)
	}
	log.Print("probe-entry")
	restore()

	data, err := os.ReadFile(filepath.Join(dir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "probe-entry") {
		t.Fatalf("log = %q", data)
	}
}

func TestSetupResetsOversizedLog(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, FileName)
	stale := strings.Repeat("old\n", maxFileSize/4+1024)
	if err := os.WriteFile(path, []byte(stale), 0o644); err != nil {
		t.Fatal(err)
	}
	restore, err := Setup(dir)
	if err != nil {
		t.Fatal(err)
	}
	log.Print("fresh-entry")
	restore()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "old") || !strings.Contains(string(data), "fresh-entry") {
		t.Fatalf("log was not reset: %q", data[:min(len(data), 120)])
	}
}

func TestSetupRejectsEmptyDirectory(t *testing.T) {
	if _, err := Setup(""); err == nil {
		t.Fatal("empty directory accepted")
	}
}
