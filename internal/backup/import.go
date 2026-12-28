package backup

import (
	"archive/zip"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"my-tools/internal/database"
)

const (
	maxSettingsSize = 8 << 20
	maxDatabaseSize = 1 << 30
)

// PrepareImport validates an archive and stages its contents for import.
func (s *Service) PrepareImport(src string) error {
	if s == nil || s.dir == "" {
		return errors.New("data directory is unavailable")
	}
	if src == "" {
		return errors.New("import path is empty")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending != "" {
		_ = os.RemoveAll(s.pending)
		s.pending = ""
	}
	r, err := zip.OpenReader(src)
	if err != nil {
		return fmt.Errorf("open import archive: %w", err)
	}
	defer r.Close()

	staging, err := os.MkdirTemp(s.dir, ".import-*")
	if err != nil {
		return fmt.Errorf("create import staging: %w", err)
	}
	cleanup := func() { _ = os.RemoveAll(staging) }
	seen := map[string]bool{}
	for _, file := range r.File {
		switch file.Name {
		case settingsEntry:
			if seen[settingsEntry] {
				cleanup()
				return fmt.Errorf("duplicate %s in archive", settingsEntry)
			}
			seen[settingsEntry] = true
			data, err := readLimited(file, maxSettingsSize)
			if err != nil {
				cleanup()
				return err
			}
			if s.validateSettings != nil {
				if err := s.validateSettings(data); err != nil {
					cleanup()
					return fmt.Errorf("invalid settings: %w", err)
				}
			}
			if err := os.WriteFile(filepath.Join(staging, settingsEntry), data, 0o644); err != nil {
				cleanup()
				return fmt.Errorf("extract settings: %w", err)
			}
		case databaseEntry:
			if seen[databaseEntry] {
				cleanup()
				return fmt.Errorf("duplicate %s in archive", databaseEntry)
			}
			seen[databaseEntry] = true
			if err := extractFile(file, filepath.Join(staging, databaseEntry), maxDatabaseSize); err != nil {
				cleanup()
				return err
			}
		default:
			cleanup()
			return fmt.Errorf("unexpected archive entry %q", file.Name)
		}
	}
	if !seen[settingsEntry] || !seen[databaseEntry] {
		cleanup()
		return errors.New("import archive is incomplete")
	}
	if err := database.ValidateFile(filepath.Join(staging, databaseEntry)); err != nil {
		cleanup()
		return fmt.Errorf("invalid database: %w", err)
	}
	s.pending = staging
	return nil
}

// DiscardImport removes any staged import files.
func (s *Service) DiscardImport() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending != "" {
		_ = os.RemoveAll(s.pending)
		s.pending = ""
	}
}

// ApplyImport replaces the live data files with the staged import.
func (s *Service) ApplyImport() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending == "" {
		return nil
	}
	staging := s.pending
	names := []string{
		settingsEntry,
		databaseEntry,
		databaseEntry + "-wal",
		databaseEntry + "-shm",
		databaseEntry + "-journal",
	}
	backups := make(map[string]string)
	removeBackups := func() {
		for _, old := range backups {
			_ = os.Remove(old)
		}
	}
	rollback := func() {
		for _, name := range names {
			target := filepath.Join(s.dir, name)
			if old, ok := backups[name]; ok {
				_ = os.Remove(target)
				_ = os.Rename(old, target)
			}
		}
	}
	for _, name := range names {
		target := filepath.Join(s.dir, name)
		if _, err := os.Stat(target); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			rollback()
			return fmt.Errorf("inspect %s: %w", name, err)
		}
		old := target + ".import-old"
		_ = os.Remove(old)
		if err := os.Rename(target, old); err != nil {
			rollback()
			return fmt.Errorf("backup %s: %w", name, err)
		}
		backups[name] = old
	}
	for _, name := range []string{settingsEntry, databaseEntry} {
		src := filepath.Join(staging, name)
		dst := filepath.Join(s.dir, name)
		if err := os.Rename(src, dst); err != nil {
			rollback()
			return fmt.Errorf("install %s: %w", name, err)
		}
	}
	removeBackups()
	_ = os.RemoveAll(staging)
	s.pending = ""
	return nil
}

func readLimited(file *zip.File, limit int64) ([]byte, error) {
	rc, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", file.Name, err)
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", file.Name, err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("%s is too large", file.Name)
	}
	return data, nil
}

func extractFile(file *zip.File, dest string, limit int64) error {
	rc, err := file.Open()
	if err != nil {
		return fmt.Errorf("read %s: %w", file.Name, err)
	}
	defer rc.Close()
	out, err := os.Create(dest)
	if err != nil {
		return fmt.Errorf("extract %s: %w", file.Name, err)
	}
	written, copyErr := io.Copy(out, io.LimitReader(rc, limit+1))
	closeErr := out.Close()
	if copyErr != nil {
		return fmt.Errorf("extract %s: %w", file.Name, copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("extract %s: %w", file.Name, closeErr)
	}
	if written > limit {
		return fmt.Errorf("%s is too large", file.Name)
	}
	return nil
}
