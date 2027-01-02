package downloader

import (
	"compress/gzip"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Spec struct {
	URL     string
	Size    int64
	SHA256  string
	GitSHA1 string
}

type Downloader struct {
	client *http.Client
}

func NewDownloader() *Downloader {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DisableCompression = true
	tr.ResponseHeaderTimeout = 30 * time.Second
	return &Downloader{client: &http.Client{
		Transport: tr,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			if req.URL.Scheme != "https" {
				return errors.New("redirect left HTTPS")
			}
			return nil
		},
	}}
}

func (d *Downloader) SetClient(c *http.Client) { d.client = c }

func (d *Downloader) Download(ctx context.Context, spec Spec, dest string, progress func(int64)) error {
	if !strings.HasPrefix(spec.URL, "https://") {
		return fmt.Errorf("downloader: refusing non-HTTPS URL")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, spec.URL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "MyTools")
	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("downloader: download %s: HTTP %d", filepath.Base(dest), resp.StatusCode)
	}
	if resp.Request.URL.Scheme != "https" {
		return fmt.Errorf("downloader: redirect left HTTPS")
	}
	f, err := os.OpenFile(dest, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	var h256 hash.Hash
	if spec.SHA256 != "" {
		h256 = sha256.New()
	}
	var hgit hash.Hash
	if spec.GitSHA1 != "" {
		hgit = sha1.New()
		hgit.Write(fmt.Appendf(nil, "blob %d\x00", spec.Size))
	}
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
				copyErr = fmt.Errorf("downloader: response exceeds %d bytes", spec.Size)
				break
			}
			if _, err := f.Write(buf[:n]); err != nil {
				copyErr = err
				break
			}
			if h256 != nil {
				h256.Write(buf[:n])
			}
			if hgit != nil {
				hgit.Write(buf[:n])
			}
			if progress != nil {
				progress(written)
			}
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
		return fmt.Errorf("downloader: size %d, want %d", written, spec.Size)
	}
	if h256 != nil {
		sum := hex.EncodeToString(h256.Sum(nil))
		if !strings.EqualFold(sum, spec.SHA256) {
			return fmt.Errorf("downloader: checksum mismatch")
		}
	}
	if hgit != nil {
		sum := hex.EncodeToString(hgit.Sum(nil))
		if !strings.EqualFold(sum, spec.GitSHA1) {
			return fmt.Errorf("downloader: checksum mismatch")
		}
	}
	return nil
}

func (d *Downloader) DownloadGzip(ctx context.Context, spec Spec, dest string, limit int64, progress func(int64)) error {
	parent := filepath.Dir(dest)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	gz, err := os.CreateTemp(parent, ".download-*.gz")
	if err != nil {
		return err
	}
	gzPath := gz.Name()
	_ = gz.Close()
	defer os.Remove(gzPath)
	if err := d.Download(ctx, spec, gzPath, progress); err != nil {
		return err
	}
	return gunzipFile(gzPath, dest, limit)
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
	if n == 0 {
		return errors.New("decompressed data is empty")
	}
	return closeErr
}
