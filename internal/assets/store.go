package assets

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

func TempDir(parent string) (string, error) {
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", err
	}
	return os.MkdirTemp(parent, ".tmp-")
}

func ReplaceDir(staging, final string) error {
	_ = os.RemoveAll(final)
	return os.Rename(staging, final)
}

func FileHasSize(path string, size int64) bool {
	info, err := os.Stat(path)
	return err == nil && info.Size() == size
}

func FileNonEmpty(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Size() > 0
}

func MarkerPath(dir string) string { return filepath.Join(dir, "installed.json") }

func ReadMarker(dir string, v any) bool {
	data, err := os.ReadFile(MarkerPath(dir))
	if err != nil {
		return false
	}
	return json.Unmarshal(data, v) == nil
}

func WriteMarker(dir string, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(MarkerPath(dir), data, 0o644)
}

func ShortHash(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}

func RemoveStaging(root string) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), ".tmp-") {
			_ = os.RemoveAll(filepath.Join(root, entry.Name()))
		}
	}
}
