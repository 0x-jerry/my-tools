package backup

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const (
	settingsEntry = "settings.json"
	databaseEntry = "my-tools.db"
)

// Database snapshots the application database to a file.
type Database interface {
	Snapshot(ctx context.Context, dest string) error
}

// Service exports and imports application data archives.
type Service struct {
	dir              string
	db               Database
	settings         func() ([]byte, error)
	validateSettings func([]byte) error

	mu      sync.Mutex
	pending string
}

// New creates a backup service rooted at the application user data directory.
func New(dir string, db Database, settings func() ([]byte, error), validateSettings func([]byte) error) *Service {
	return &Service{
		dir:              dir,
		db:               db,
		settings:         settings,
		validateSettings: validateSettings,
	}
}

// Export writes a zip archive containing the database snapshot and settings.
func (s *Service) Export(ctx context.Context, dest string) error {
	if s == nil || s.dir == "" {
		return errors.New("data directory is unavailable")
	}
	if dest == "" {
		return errors.New("export path is empty")
	}
	if s.db == nil || s.settings == nil {
		return errors.New("backup service is unavailable")
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	settingsData, err := s.settings()
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}
	snapshot, err := os.CreateTemp("", "my-tools-snapshot-*.db")
	if err != nil {
		return fmt.Errorf("create database snapshot: %w", err)
	}
	snapshotPath := snapshot.Name()
	_ = snapshot.Close()
	defer os.Remove(snapshotPath)
	if err := s.db.Snapshot(ctx, snapshotPath); err != nil {
		return err
	}

	absDest, err := filepath.Abs(dest)
	if err != nil {
		return fmt.Errorf("export path: %w", err)
	}
	destDir := filepath.Dir(absDest)
	tmp, err := os.CreateTemp(destDir, ".my-tools-backup-*.zip")
	if err != nil {
		return fmt.Errorf("create export archive: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
	}
	zw := zip.NewWriter(tmp)
	if err := writeBytes(zw, settingsEntry, settingsData); err != nil {
		cleanup()
		return err
	}
	if err := writeFile(zw, databaseEntry, snapshotPath); err != nil {
		cleanup()
		return err
	}
	if err := zw.Close(); err != nil {
		cleanup()
		return fmt.Errorf("finish export archive: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close export archive: %w", err)
	}
	if err := replaceFile(tmpPath, absDest); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("save export archive: %w", err)
	}
	return nil
}

func replaceFile(src, dest string) error {
	err := os.Rename(src, dest)
	if err == nil {
		return nil
	}
	if removeErr := os.Remove(dest); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
		return err
	}
	return os.Rename(src, dest)
}

func writeBytes(zw *zip.Writer, name string, data []byte) error {
	w, err := createEntry(zw, name)
	if err != nil {
		return err
	}
	if _, err := w.Write(data); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}
	return nil
}

func writeFile(zw *zip.Writer, name, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", name, err)
	}
	defer f.Close()
	w, err := createEntry(zw, name)
	if err != nil {
		return err
	}
	if _, err := io.Copy(w, f); err != nil {
		return fmt.Errorf("write %s: %w", name, err)
	}
	return nil
}

func createEntry(zw *zip.Writer, name string) (io.Writer, error) {
	header := &zip.FileHeader{
		Name:     name,
		Method:   zip.Deflate,
		Modified: time.Now(),
	}
	w, err := zw.CreateHeader(header)
	if err != nil {
		return nil, fmt.Errorf("add %s: %w", name, err)
	}
	return w, nil
}
