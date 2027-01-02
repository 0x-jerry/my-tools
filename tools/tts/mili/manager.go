package mili

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"my-tools/internal/assets"
)

var (
	ErrIncomplete = errors.New("tts: assets are not installed")
	ErrBusy       = errors.New("tts: operation already running")
)

type Paths struct {
	Wasm     string
	Yomi     string
	Trunk    string
	Adapters map[string]string
}

type Manager struct {
	root       string
	catalog    Catalog
	downloader *assets.Downloader
	mu         sync.Mutex
}

type marker struct {
	WasmSHA  string            `json:"wasmSha"`
	YomiSHA  string            `json:"yomiSha"`
	TrunkSHA string            `json:"trunkSha"`
	Films    map[string]string `json:"films"`
}

func NewManager(dataDir string, catalog Catalog) *Manager {
	return &Manager{
		root:       filepath.Join(dataDir, "tts"),
		catalog:    catalog,
		downloader: assets.NewDownloader(),
	}
}

func (m *Manager) SetClient(c *http.Client) { m.downloader.SetClient(c) }

func (m *Manager) Catalog() Catalog { return m.catalog }

func (m *Manager) TotalBytes() int64 { return m.catalog.TotalBytes() }

func (m *Manager) bundleDir() string {
	return filepath.Join(m.root, "engine-"+assets.ShortHash(m.catalog.Wasm.SHA256))
}

func (m *Manager) filePaths(dir string) Paths {
	adapters := make(map[string]string, len(m.catalog.Voices))
	for _, v := range m.catalog.Voices {
		adapters[v.ID] = filepath.Join(dir, v.ID+".film.gguf")
	}
	return Paths{
		Wasm:     filepath.Join(dir, "mili.wasm"),
		Yomi:     filepath.Join(dir, "yomi.gguf"),
		Trunk:    filepath.Join(dir, "trunk.gguf"),
		Adapters: adapters,
	}
}

func (m *Manager) Installed() bool {
	dir := m.bundleDir()
	var got marker
	if !assets.ReadMarker(dir, &got) {
		return false
	}
	if got.WasmSHA != m.catalog.Wasm.SHA256 || got.YomiSHA != m.catalog.Yomi.SHA256 || got.TrunkSHA != m.catalog.Trunk.SHA256 {
		return false
	}
	if len(got.Films) != len(m.catalog.Voices) {
		return false
	}
	p := m.filePaths(dir)
	if !assets.FileHasSize(p.Wasm, m.catalog.Wasm.Size) ||
		!assets.FileHasSize(p.Yomi, m.catalog.Yomi.Size) ||
		!assets.FileHasSize(p.Trunk, m.catalog.Trunk.Size) {
		return false
	}
	for _, v := range m.catalog.Voices {
		if got.Films[v.ID] != v.Film.SHA256 || !assets.FileHasSize(p.Adapters[v.ID], v.Film.Size) {
			return false
		}
	}
	return true
}

func (m *Manager) Paths() (Paths, error) {
	if !m.Installed() {
		return Paths{}, ErrIncomplete
	}
	return m.filePaths(m.bundleDir()), nil
}

func (m *Manager) Install(ctx context.Context, progress func(downloaded, total int64)) error {
	if !m.mu.TryLock() {
		return ErrBusy
	}
	defer m.mu.Unlock()
	if m.Installed() {
		if progress != nil {
			total := m.TotalBytes()
			progress(total, total)
		}
		return nil
	}
	if err := os.MkdirAll(m.root, 0o755); err != nil {
		return err
	}
	dir := m.bundleDir()
	staging, err := assets.TempDir(filepath.Dir(dir))
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	total := m.TotalBytes()
	var done int64
	items := []struct {
		name string
		spec FileSpec
	}{
		{"mili.wasm", m.catalog.Wasm},
		{"yomi.gguf", m.catalog.Yomi},
		{"trunk.gguf", m.catalog.Trunk},
	}
	for _, v := range m.catalog.Voices {
		items = append(items, struct {
			name string
			spec FileSpec
		}{v.ID + ".film.gguf", v.Film})
	}
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return err
		}
		base := done
		err := m.downloader.Download(ctx, assets.Spec{
			URL:    item.spec.URL,
			Size:   item.spec.Size,
			SHA256: item.spec.SHA256,
		}, filepath.Join(staging, item.name), func(n int64) {
			if progress != nil {
				progress(base+n, total)
			}
		})
		if err != nil {
			return fmt.Errorf("tts: %s: %w", item.name, err)
		}
		done += item.spec.Size
		if progress != nil {
			progress(done, total)
		}
	}
	films := make(map[string]string, len(m.catalog.Voices))
	for _, v := range m.catalog.Voices {
		films[v.ID] = v.Film.SHA256
	}
	if err := assets.WriteMarker(staging, marker{
		WasmSHA:  m.catalog.Wasm.SHA256,
		YomiSHA:  m.catalog.Yomi.SHA256,
		TrunkSHA: m.catalog.Trunk.SHA256,
		Films:    films,
	}); err != nil {
		return err
	}
	return assets.ReplaceDir(staging, dir)
}

func (m *Manager) Delete() error {
	if !m.mu.TryLock() {
		return ErrBusy
	}
	defer m.mu.Unlock()
	return os.RemoveAll(m.bundleDir())
}
