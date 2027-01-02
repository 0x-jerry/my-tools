package downloader

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

var (
	ErrUnknown = errors.New("downloader: unknown resource")
	ErrBusy    = errors.New("downloader: resource busy")
	ErrInvalid = errors.New("downloader: invalid resource")
)

type Status string

const (
	StatusMissing     Status = "missing"
	StatusDownloading Status = "downloading"
	StatusInstalled   Status = "installed"
	StatusFailed      Status = "failed"
)

type File struct {
	Name        string
	Spec        Spec
	Gzip        bool
	UnpackLimit int64
}

type Resource struct {
	ID    string
	Name  func(locale string) string
	Hash  string
	Dir   string
	Files []File
	Adopt func(dir string) bool
}

type FileState struct {
	Name       string
	Hash       string
	Status     Status
	Downloaded int64
	Total      int64
	Err        error
}

type State struct {
	ID         string
	Hash       string
	Status     Status
	Downloaded int64
	Total      int64
	Err        error
	Files      []FileState
}

func validateResource(r Resource) error {
	if strings.TrimSpace(r.ID) == "" {
		return fmt.Errorf("%w: empty id", ErrInvalid)
	}
	dir, err := cleanRelative(r.Dir)
	if err != nil {
		return fmt.Errorf("%w: resource %s dir: %v", ErrInvalid, r.ID, err)
	}
	r.Dir = dir
	if len(r.Files) == 0 {
		return fmt.Errorf("%w: resource %s has no files", ErrInvalid, r.ID)
	}
	seen := map[string]bool{}
	for _, f := range r.Files {
		name, err := cleanRelative(f.Name)
		if err != nil {
			return fmt.Errorf("%w: resource %s file: %v", ErrInvalid, r.ID, err)
		}
		if seen[name] {
			return fmt.Errorf("%w: resource %s duplicate file %s", ErrInvalid, r.ID, name)
		}
		seen[name] = true
		if f.Spec.Size <= 0 {
			return fmt.Errorf("%w: resource %s file %s size", ErrInvalid, r.ID, name)
		}
		if f.Spec.SHA256 == "" && f.Spec.GitSHA1 == "" {
			return fmt.Errorf("%w: resource %s file %s checksum", ErrInvalid, r.ID, name)
		}
		if f.Gzip && f.UnpackLimit <= 0 {
			return fmt.Errorf("%w: resource %s file %s unpack limit", ErrInvalid, r.ID, name)
		}
	}
	return nil
}

func cleanRelative(path string) (string, error) {
	if path == "" || filepath.IsAbs(path) || filepath.VolumeName(path) != "" {
		return "", errors.New("must be relative")
	}
	clean := filepath.Clean(path)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", errors.New("escapes root")
	}
	return clean, nil
}
