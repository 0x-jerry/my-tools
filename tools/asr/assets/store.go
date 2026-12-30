package assets

import "os"
import "path/filepath"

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
