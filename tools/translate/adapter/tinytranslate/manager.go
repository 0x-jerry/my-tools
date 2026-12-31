package tinytranslate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"my-tools/internal/assets"
	"my-tools/tools/translate/adapter"
)

type Manager struct {
	root       string
	catalog    Catalog
	downloader *assets.Downloader
	mu         sync.Mutex
}

type marker struct {
	GitSHA1 string `json:"gitSha1"`
	Size    int64  `json:"size"`
}

func NewManager(dataDir string, catalog Catalog) *Manager {
	return &Manager{
		root:       filepath.Join(dataDir, "translate", "tinytranslate"),
		catalog:    catalog,
		downloader: assets.NewDownloader(),
	}
}

func (m *Manager) SetClient(c *http.Client) { m.downloader.SetClient(c) }

func (m *Manager) WasmPath() (string, error) {
	dir := filepath.Join(m.root, "wasm-"+shortHash(m.catalog.Wasm.GitSHA1))
	path := filepath.Join(dir, "tinytranslate.wasm")
	if !installedFile(dir, path, m.catalog.Wasm) {
		return "", adapter.ErrIncomplete
	}
	return path, nil
}

func (m *Manager) resourcePath(req requirement) (string, bool) {
	key := req.key
	if key == "" {
		key = req.asset.Kind + "-" + shortHash(req.file.GitSHA1)
	}
	dir := filepath.Join(m.root, key)
	path := filepath.Join(dir, req.name)
	return path, installedFile(dir, path, req.file)
}

func installedFile(dir, path string, spec FileSpec) bool {
	data, err := os.ReadFile(filepath.Join(dir, "installed.json"))
	if err != nil {
		return false
	}
	var got marker
	if json.Unmarshal(data, &got) != nil {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && got.GitSHA1 == spec.GitSHA1 && got.Size == info.Size() && info.Size() > 0
}

func (m *Manager) Plan(from, to string) (adapter.Plan, error) {
	reqs, err := m.catalog.requirements(from, to)
	if err != nil {
		return adapter.Plan{}, err
	}
	var plan adapter.Plan
	if _, err := m.WasmPath(); err != nil {
		plan.Missing = append(plan.Missing, adapter.Asset{ID: "engine", Kind: AssetCore, Bytes: m.catalog.Wasm.Size})
		plan.Bytes += m.catalog.Wasm.Size
	}
	for _, req := range reqs {
		if _, ok := m.resourcePath(req); ok {
			continue
		}
		plan.Missing = append(plan.Missing, req.asset)
		plan.Bytes += req.asset.Bytes
	}
	return plan, nil
}

func (m *Manager) Install(ctx context.Context, from, to string, progress func(adapter.Progress)) error {
	if !m.mu.TryLock() {
		return adapter.ErrBusy
	}
	defer m.mu.Unlock()
	reqs, err := m.catalog.requirements(from, to)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(m.root, 0o755); err != nil {
		return err
	}
	removeStaging(m.root)
	wasmMissing := false
	if _, err := m.WasmPath(); err != nil {
		wasmMissing = true
	}
	if err := m.installWasmLocked(ctx); err != nil {
		return err
	}
	var total int64
	if wasmMissing {
		total += m.catalog.Wasm.Size
	}
	var pending []requirement
	for _, req := range reqs {
		if _, ok := m.resourcePath(req); ok {
			continue
		}
		pending = append(pending, req)
		total += req.file.Size
	}
	var done int64
	if wasmMissing {
		done = m.catalog.Wasm.Size
		if progress != nil {
			progress(adapter.Progress{Downloaded: done, Total: total})
		}
	}
	if len(pending) == 0 {
		if progress != nil {
			progress(adapter.Progress{Downloaded: total, Total: total})
		}
		return nil
	}
	for _, req := range pending {
		dir := m.resourceDir(req)
		path := filepath.Join(dir, req.name)
		base := done
		err := m.installFile(ctx, req, dir, path, true, func(n int64) {
			if progress != nil {
				progress(adapter.Progress{Downloaded: base + n, Total: total})
			}
		})
		if err != nil {
			return err
		}
		done += req.file.Size
		if progress != nil {
			progress(adapter.Progress{Downloaded: done, Total: total})
		}
	}
	return nil
}

func (m *Manager) installWasmLocked(ctx context.Context) error {
	dir := filepath.Join(m.root, "wasm-"+shortHash(m.catalog.Wasm.GitSHA1))
	path := filepath.Join(dir, "tinytranslate.wasm")
	if installedFile(dir, path, m.catalog.Wasm) {
		return nil
	}
	req := requirement{file: m.catalog.Wasm, name: "tinytranslate.wasm"}
	return m.installFile(ctx, req, dir, path, false, nil)
}

func (m *Manager) resourceDir(req requirement) string {
	key := req.key
	if key == "" {
		key = req.asset.Kind + "-" + shortHash(req.file.GitSHA1)
	}
	return filepath.Join(m.root, key)
}

func (m *Manager) installFile(ctx context.Context, req requirement, dir, path string, gz bool, progress func(int64)) error {
	if err := os.MkdirAll(m.root, 0o755); err != nil {
		return err
	}
	staging, err := assets.TempDir(m.root)
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	spec := assets.Spec{URL: req.file.URL, Size: req.file.Size, GitSHA1: req.file.GitSHA1}
	dest := filepath.Join(staging, req.name)
	if gz {
		err = m.downloader.DownloadGzip(ctx, spec, dest, maxUnpack, progress)
	} else {
		err = m.downloader.Download(ctx, spec, dest, progress)
	}
	if err != nil {
		return fmt.Errorf("tinytranslate: %s: %w", req.name, err)
	}
	info, err := os.Stat(dest)
	if err != nil {
		return err
	}
	if info.Size() <= 0 || info.Size() > maxUnpack {
		return errors.New("tinytranslate: invalid model size")
	}
	if err := writeMarker(staging, marker{GitSHA1: req.file.GitSHA1, Size: info.Size()}); err != nil {
		return err
	}
	return assets.ReplaceDir(staging, dir)
}

func writeMarker(dir string, v marker) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "installed.json"), data, 0o644)
}

func removeStaging(root string) {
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

func (m *Manager) DeleteAll() error {
	if !m.mu.TryLock() {
		return adapter.ErrBusy
	}
	defer m.mu.Unlock()
	return os.RemoveAll(m.root)
}

func (m *Manager) Paths(from, to string) (wasm string, files []string, err error) {
	if !m.catalog.supports(from, to) {
		return "", nil, adapter.ErrUnsupported
	}
	wasm, err = m.WasmPath()
	if err != nil {
		return "", nil, err
	}
	reqs, err := m.catalog.requirements(from, to)
	if err != nil {
		return "", nil, err
	}
	for _, req := range reqs {
		path, ok := m.resourcePath(req)
		if !ok {
			return "", nil, adapter.ErrIncomplete
		}
		files = append(files, path)
	}
	return wasm, files, nil
}
