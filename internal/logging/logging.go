package logging

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

const (
	FileName    = "my-tools.log"
	maxFileSize = 2 << 20
)

// Setup appends diagnostic logs to FileName in dir, starting the file over
// when it grew past maxFileSize. It returns a function that restores the
// standard logger's previous output and closes the file.
func Setup(dir string) (func(), error) {
	if dir == "" {
		return nil, errors.New("logging: empty directory")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("logging: create directory: %w", err)
	}
	path := filepath.Join(dir, FileName)
	if fi, err := os.Stat(path); err == nil && fi.Size() > maxFileSize {
		if err := os.Truncate(path, 0); err != nil {
			return nil, fmt.Errorf("logging: reset log file: %w", err)
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("logging: open log file: %w", err)
	}
	prev := log.Writer()
	log.SetOutput(io.MultiWriter(os.Stderr, f))
	return func() {
		log.SetOutput(prev)
		_ = f.Close()
	}, nil
}
