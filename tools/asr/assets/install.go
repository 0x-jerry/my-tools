package assets

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type progressWriter struct {
	done, total int64
	fn          func(Progress)
}

func (p *progressWriter) add(n int64) {
	p.done += n
	if p.fn != nil {
		p.fn(Progress{Downloaded: p.done, Total: p.total})
	}
}

func tempDir(parent string) (string, error) {
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", err
	}
	return os.MkdirTemp(parent, ".tmp-")
}

func replaceDir(staging, final string) error {
	_ = os.RemoveAll(final)
	if err := os.Rename(staging, final); err != nil {
		return err
	}
	return nil
}

func writeMarker(dir string, m marker) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "installed.json"), data, 0o644)
}

func (m *Manager) installEngine(ctx context.Context, progress *progressWriter) error {
	final := m.wasmDir()
	staging, err := tempDir(filepath.Dir(final))
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	if err := m.downloadFile(ctx, m.catalog.Wasm, filepath.Join(staging, "tinyasr.wasm"), progress); err != nil {
		return err
	}
	if err := m.downloadGzip(ctx, m.catalog.TinyLID, filepath.Join(staging, "tinylid.bin"), 32<<20, progress); err != nil {
		return fmt.Errorf("asr assets: language id: %w", err)
	}
	if err := m.downloadGzip(ctx, m.catalog.VAD, filepath.Join(staging, "vad.onnx"), 32<<20, progress); err != nil {
		return fmt.Errorf("asr assets: vad: %w", err)
	}
	if err := writeMarker(staging, marker{
		WasmSHA: m.catalog.Wasm.SHA256,
		LIDSHA:  m.catalog.TinyLID.SHA256,
		VADSHA:  m.catalog.VAD.SHA256,
	}); err != nil {
		return err
	}
	return replaceDir(staging, final)
}

func (m *Manager) installModel(ctx context.Context, lang string, spec ModelSpec, progress *progressWriter) error {
	final, _, _ := m.modelDir(lang)
	staging, err := tempDir(filepath.Dir(final))
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	if err := m.downloadGzip(ctx, spec.Model, filepath.Join(staging, spec.File), 160<<20, progress); err != nil {
		return fmt.Errorf("asr assets: model: %w", err)
	}
	if err := writeMarker(staging, marker{ModelSHA: spec.Model.SHA256}); err != nil {
		return err
	}
	return replaceDir(staging, final)
}

func (m *Manager) downloadGzip(ctx context.Context, spec Spec, dest string, limit int64, progress *progressWriter) error {
	parent := filepath.Dir(dest)
	gz, err := os.CreateTemp(parent, ".download-*.gz")
	if err != nil {
		return err
	}
	gzPath := gz.Name()
	_ = gz.Close()
	defer os.Remove(gzPath)
	if err := m.downloadFile(ctx, spec, gzPath, progress); err != nil {
		return err
	}
	return gunzipFile(gzPath, dest, limit)
}

func (m *Manager) downloadFile(ctx context.Context, spec Spec, dest string, progress *progressWriter) error {
	if !strings.HasPrefix(spec.URL, "https://") {
		return fmt.Errorf("asr assets: refusing non-HTTPS URL")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, spec.URL, nil)
	if err != nil {
		return err
	}
	resp, err := m.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("asr assets: download %s: HTTP %d", filepath.Base(dest), resp.StatusCode)
	}
	if resp.Request.URL.Scheme != "https" {
		return fmt.Errorf("asr assets: redirect left HTTPS")
	}
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	h := sha256.New()
	written := int64(0)
	buf := make([]byte, 128<<10)
	var copyErr error
	for {
		if err := ctx.Err(); err != nil {
			copyErr = err
			break
		}
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			written += int64(n)
			if written > spec.Size {
				copyErr = fmt.Errorf("asr assets: response exceeds %d bytes", spec.Size)
				break
			}
			if _, err := f.Write(buf[:n]); err != nil {
				copyErr = err
				break
			}
			h.Write(buf[:n])
			progress.add(int64(n))
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			copyErr = rerr
			break
		}
	}
	closeErr := f.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if written != spec.Size {
		return fmt.Errorf("asr assets: size %d, want %d", written, spec.Size)
	}
	sum := hex.EncodeToString(h.Sum(nil))
	if !strings.EqualFold(sum, spec.SHA256) {
		return fmt.Errorf("asr assets: checksum mismatch")
	}
	return nil
}

func gunzipFile(src, dst string, limit int64) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	zr, err := gzip.NewReader(in)
	if err != nil {
		return err
	}
	defer zr.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	n, copyErr := io.Copy(out, io.LimitReader(zr, limit+1))
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	if n > limit {
		return errors.New("decompressed data exceeds limit")
	}
	return closeErr
}
