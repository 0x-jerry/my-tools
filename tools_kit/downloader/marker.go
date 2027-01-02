package downloader

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const markerVersion = 1

type marker struct {
	Version  int              `json:"version"`
	Resource string           `json:"resource"`
	Files    map[string]mfile `json:"files"`
}

type mfile struct {
	SpecSize      int64  `json:"specSize"`
	InstalledSize int64  `json:"installedSize"`
	SHA256        string `json:"sha256,omitempty"`
	GitSHA1       string `json:"gitSha1,omitempty"`
}

func writeResourceMarker(dir string, res Resource) error {
	m := marker{Version: markerVersion, Resource: res.ID, Files: map[string]mfile{}}
	for _, f := range res.Files {
		info, err := os.Stat(filepath.Join(dir, f.Name))
		if err != nil {
			return err
		}
		if info.IsDir() || info.Size() <= 0 {
			return os.ErrInvalid
		}
		m.Files[filepath.ToSlash(f.Name)] = mfile{
			SpecSize:      f.Spec.Size,
			InstalledSize: info.Size(),
			SHA256:        f.Spec.SHA256,
			GitSHA1:       f.Spec.GitSHA1,
		}
	}
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	tmp := MarkerPath(dir) + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, MarkerPath(dir)); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func verifyResourceMarker(dir string, res Resource) bool {
	data, err := os.ReadFile(MarkerPath(dir))
	if err != nil {
		return false
	}
	var m marker
	if json.Unmarshal(data, &m) != nil || m.Version != markerVersion || m.Resource != res.ID || len(m.Files) != len(res.Files) {
		return false
	}
	for _, f := range res.Files {
		got, ok := m.Files[filepath.ToSlash(f.Name)]
		if !ok || got.SpecSize != f.Spec.Size || got.InstalledSize <= 0 ||
			got.SHA256 != f.Spec.SHA256 || got.GitSHA1 != f.Spec.GitSHA1 {
			return false
		}
		info, err := os.Stat(filepath.Join(dir, f.Name))
		if err != nil || info.IsDir() || info.Size() != got.InstalledSize {
			return false
		}
	}
	return true
}
