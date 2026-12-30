package tinyasr

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"my-tools/tools/asr/adapter"
	"my-tools/tools/asr/assets"
)

type EnginePaths struct {
	Wasm string
	LID  string
	VAD  string
}

type Paths struct {
	Wasm  string
	LID   string
	VAD   string
	Model string
}

type Manager struct {
	root       string
	catalog    Catalog
	downloader *assets.Downloader
	locksMu    sync.Mutex
	locks      map[string]*sync.Mutex
}

func NewManager(dataDir string, catalog Catalog) *Manager {
	return &Manager{
		root:       filepath.Join(dataDir, "asr"),
		catalog:    catalog,
		downloader: assets.NewDownloader(),
	}
}

func (m *Manager) SetClient(c *http.Client) { m.downloader.SetClient(c) }

func (m *Manager) Catalog() Catalog { return m.catalog }

func (m *Manager) tryLock(key string) (func(), bool) {
	m.locksMu.Lock()
	if m.locks == nil {
		m.locks = map[string]*sync.Mutex{}
	}
	lock := m.locks[key]
	if lock == nil {
		lock = &sync.Mutex{}
		m.locks[key] = lock
	}
	m.locksMu.Unlock()
	if !lock.TryLock() {
		return nil, false
	}
	return lock.Unlock, true
}

func shortHash(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}

func (m *Manager) wasmDir() string {
	return filepath.Join(m.root, "wasm", shortHash(m.catalog.Wasm.SHA256))
}
func (m *Manager) modelDir(lang string) (string, ModelSpec, error) {
	spec, ok := m.catalog.Models[lang]
	if !ok {
		return "", ModelSpec{}, adapter.ErrLanguage
	}
	return filepath.Join(m.root, "models", lang+"-"+shortHash(spec.Model.SHA256)), spec, nil
}
func (m *Manager) wasmPath() string { return filepath.Join(m.wasmDir(), "tinyasr.wasm") }
func (m *Manager) lidPath() string  { return filepath.Join(m.wasmDir(), "tinylid.bin") }
func (m *Manager) vadPath() string  { return filepath.Join(m.wasmDir(), "vad.onnx") }

type marker struct {
	WasmSHA  string `json:"wasmSha,omitempty"`
	LIDSHA   string `json:"lidSha,omitempty"`
	VADSHA   string `json:"vadSha,omitempty"`
	ModelSHA string `json:"modelSha,omitempty"`
}

func readMarker(dir string) (marker, bool) {
	data, err := os.ReadFile(assets.MarkerPath(dir))
	if err != nil {
		return marker{}, false
	}
	var got marker
	if json.Unmarshal(data, &got) != nil {
		return marker{}, false
	}
	return got, true
}

func writeMarker(dir string, v marker) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return os.WriteFile(assets.MarkerPath(dir), data, 0o644)
}

func (m *Manager) EngineInstalled() bool {
	dir := m.wasmDir()
	got, ok := readMarker(dir)
	return ok && got.WasmSHA == m.catalog.Wasm.SHA256 && got.LIDSHA == m.catalog.TinyLID.SHA256 &&
		got.VADSHA == m.catalog.VAD.SHA256 && assets.FileHasSize(m.wasmPath(), m.catalog.Wasm.Size) &&
		assets.FileNonEmpty(m.lidPath()) && assets.FileNonEmpty(m.vadPath())
}

func (m *Manager) ModelInstalled(lang string) bool {
	dir, spec, err := m.modelDir(lang)
	if err != nil {
		return false
	}
	got, ok := readMarker(dir)
	return ok && got.ModelSHA == spec.Model.SHA256 && assets.FileNonEmpty(filepath.Join(dir, spec.File))
}

func (m *Manager) Installed(lang string) bool {
	if _, ok := m.catalog.Models[lang]; !ok {
		return false
	}
	return m.EngineInstalled() && m.ModelInstalled(lang)
}

func (m *Manager) InstalledModels() []string {
	var out []string
	for _, lang := range m.catalog.Languages() {
		if m.ModelInstalled(lang) {
			out = append(out, lang)
		}
	}
	return out
}

func (m *Manager) EnginePaths() (EnginePaths, error) {
	if !m.EngineInstalled() {
		return EnginePaths{}, adapter.ErrIncomplete
	}
	return EnginePaths{Wasm: m.wasmPath(), LID: m.lidPath(), VAD: m.vadPath()}, nil
}

func (m *Manager) Paths(lang string) (Paths, error) {
	spec, ok := m.catalog.Models[lang]
	if !ok {
		return Paths{}, adapter.ErrLanguage
	}
	if !m.Installed(lang) {
		return Paths{}, adapter.ErrIncomplete
	}
	dir, _, _ := m.modelDir(lang)
	return Paths{
		Wasm:  m.wasmPath(),
		LID:   m.lidPath(),
		VAD:   m.vadPath(),
		Model: filepath.Join(dir, spec.File),
	}, nil
}

func (m *Manager) InstallEngine(ctx context.Context, progress func(adapter.Progress)) error {
	unlock, ok := m.tryLock("engine")
	if !ok {
		return adapter.ErrBusy
	}
	defer unlock()
	if m.EngineInstalled() {
		if progress != nil {
			progress(adapter.Progress{})
		}
		return nil
	}
	total := m.catalog.Wasm.Size + m.catalog.TinyLID.Size + m.catalog.VAD.Size
	tracker := newProgress(total, progress)
	if err := os.MkdirAll(m.root, 0o755); err != nil {
		return err
	}
	final := m.wasmDir()
	staging, err := assets.TempDir(filepath.Dir(final))
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	if err := tracker.track(func(cb func(int64)) error {
		return m.downloader.Download(ctx, m.catalog.Wasm, filepath.Join(staging, "tinyasr.wasm"), cb)
	}); err != nil {
		return err
	}
	if err := tracker.track(func(cb func(int64)) error {
		return m.downloader.DownloadGzip(ctx, m.catalog.TinyLID, filepath.Join(staging, "tinylid.bin"), 32<<20, cb)
	}); err != nil {
		return fmt.Errorf("asr assets: language id: %w", err)
	}
	if err := tracker.track(func(cb func(int64)) error {
		return m.downloader.DownloadGzip(ctx, m.catalog.VAD, filepath.Join(staging, "vad.onnx"), 32<<20, cb)
	}); err != nil {
		return fmt.Errorf("asr assets: vad: %w", err)
	}
	if err := writeMarker(staging, marker{
		WasmSHA: m.catalog.Wasm.SHA256,
		LIDSHA:  m.catalog.TinyLID.SHA256,
		VADSHA:  m.catalog.VAD.SHA256,
	}); err != nil {
		return err
	}
	return assets.ReplaceDir(staging, final)
}

func (m *Manager) InstallModel(ctx context.Context, lang string, progress func(adapter.Progress)) error {
	if _, ok := m.catalog.Models[lang]; !ok {
		return adapter.ErrLanguage
	}
	unlock, ok := m.tryLock("model:" + lang)
	if !ok {
		return adapter.ErrBusy
	}
	defer unlock()
	if m.ModelInstalled(lang) {
		if progress != nil {
			progress(adapter.Progress{})
		}
		return nil
	}
	_, spec, _ := m.modelDir(lang)
	tracker := newProgress(spec.Model.Size, progress)
	if err := os.MkdirAll(m.root, 0o755); err != nil {
		return err
	}
	final, _, _ := m.modelDir(lang)
	staging, err := assets.TempDir(filepath.Dir(final))
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	if err := tracker.track(func(cb func(int64)) error {
		return m.downloader.DownloadGzip(ctx, spec.Model, filepath.Join(staging, spec.File), 160<<20, cb)
	}); err != nil {
		return fmt.Errorf("asr assets: model: %w", err)
	}
	if err := writeMarker(staging, marker{ModelSHA: spec.Model.SHA256}); err != nil {
		return err
	}
	return assets.ReplaceDir(staging, final)
}

func (m *Manager) DeleteEngine() error {
	unlock, ok := m.tryLock("engine")
	if !ok {
		return adapter.ErrBusy
	}
	defer unlock()
	return os.RemoveAll(m.wasmDir())
}

func (m *Manager) DeleteModel(lang string) error {
	dir, _, err := m.modelDir(lang)
	if err != nil {
		return err
	}
	unlock, ok := m.tryLock("model:" + lang)
	if !ok {
		return adapter.ErrBusy
	}
	defer unlock()
	return os.RemoveAll(dir)
}

type progressTracker struct {
	done, total int64
	fn          func(adapter.Progress)
}

func newProgress(total int64, fn func(adapter.Progress)) *progressTracker {
	return &progressTracker{total: total, fn: fn}
}

func (p *progressTracker) report(done int64) {
	p.done = done
	if p.fn != nil {
		p.fn(adapter.Progress{Downloaded: p.done, Total: p.total})
	}
}

func (p *progressTracker) track(run func(func(int64)) error) error {
	base := p.done
	return run(func(n int64) { p.report(base + n) })
}
