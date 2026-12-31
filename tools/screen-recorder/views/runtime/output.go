package runtime

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func reserveOutput(dir string, now time.Time) (string, string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	base := "录屏 " + now.Format("2006-01-02 15-04-05")
	for n := 1; n <= 999; n++ {
		name := base
		if n > 1 {
			name = fmt.Sprintf("%s (%d)", base, n)
		}
		final := filepath.Join(dir, name+".mp4")
		part := filepath.Join(dir, name+".part.mp4")
		if _, err := os.Stat(final); err == nil {
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", "", err
		}
		f, err := os.OpenFile(part, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", "", err
		}
		_ = f.Close()
		return final, part, nil
	}
	return "", "", errors.New("screen-recorder: no free output name")
}
