package assets

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	ErrBusy       = errors.New("asr assets: operation already running")
	ErrLanguage   = errors.New("asr assets: unsupported language")
	ErrIncomplete = errors.New("asr assets: component is not installed")
)

// Progress reports downloaded bytes for one item.
type Progress struct {
	Downloaded int64 `json:"downloaded"`
	Total      int64 `json:"total"`
}

// EnginePaths are the installed shared engine files.
type EnginePaths struct {
	Wasm string
	LID  string
	VAD  string
}

// Paths are the installed files for one language.
type Paths struct {
	Wasm  string
	LID   string
	VAD   string
	Model string
}

// Manager downloads and atomically installs pinned assets.
type Manager struct {
	root    string
	catalog Catalog
	client  *http.Client
	mu      sync.Mutex
}

// NewManager creates a manager rooted in the application data directory.
func NewManager(dataDir string, catalog Catalog) *Manager {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DisableCompression = true
	tr.ResponseHeaderTimeout = 30 * time.Second
	return &Manager{
		root:    filepath.Join(dataDir, "asr"),
		catalog: catalog,
		client: &http.Client{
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
		},
	}
}

// SetClient replaces the HTTP client; used by tests with a local TLS server.
func (m *Manager) SetClient(c *http.Client) { m.client = c }

// Catalog returns the pinned catalog.
func (m *Manager) Catalog() Catalog { return m.catalog }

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
		return "", ModelSpec{}, ErrLanguage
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
	data, err := os.ReadFile(filepath.Join(dir, "installed.json"))
	if err != nil {
		return marker{}, false
	}
	var got marker
	if json.Unmarshal(data, &got) != nil {
		return marker{}, false
	}
	return got, true
}

func fileHasSize(path string, size int64) bool {
	info, err := os.Stat(path)
	return err == nil && info.Size() == size
}

func fileNonEmpty(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Size() > 0
}

// EngineInstalled reports whether Wasm, TinyLID and VAD are present.
func (m *Manager) EngineInstalled() bool {
	dir := m.wasmDir()
	got, ok := readMarker(dir)
	return ok && got.WasmSHA == m.catalog.Wasm.SHA256 && got.LIDSHA == m.catalog.TinyLID.SHA256 &&
		got.VADSHA == m.catalog.VAD.SHA256 && fileHasSize(m.wasmPath(), m.catalog.Wasm.Size) &&
		fileNonEmpty(m.lidPath()) && fileNonEmpty(m.vadPath())
}

// ModelInstalled reports whether the model file for one language is present.
func (m *Manager) ModelInstalled(lang string) bool {
	dir, spec, err := m.modelDir(lang)
	if err != nil {
		return false
	}
	got, ok := readMarker(dir)
	return ok && got.ModelSHA == spec.Model.SHA256 && fileNonEmpty(filepath.Join(dir, spec.File))
}

// Installed reports whether the engine and the model for a language are ready.
func (m *Manager) Installed(lang string) bool {
	if _, ok := m.catalog.Models[lang]; !ok {
		return false
	}
	return m.EngineInstalled() && m.ModelInstalled(lang)
}

// InstalledModels returns installed language models in catalog order.
func (m *Manager) InstalledModels() []string {
	var out []string
	for _, lang := range m.catalog.Languages() {
		if m.ModelInstalled(lang) {
			out = append(out, lang)
		}
	}
	return out
}

// EnginePaths returns the installed shared engine paths.
func (m *Manager) EnginePaths() (EnginePaths, error) {
	if !m.EngineInstalled() {
		return EnginePaths{}, ErrIncomplete
	}
	return EnginePaths{Wasm: m.wasmPath(), LID: m.lidPath(), VAD: m.vadPath()}, nil
}

// Paths returns the installed component paths for a language.
func (m *Manager) Paths(lang string) (Paths, error) {
	spec, ok := m.catalog.Models[lang]
	if !ok {
		return Paths{}, ErrLanguage
	}
	if !m.Installed(lang) {
		return Paths{}, ErrIncomplete
	}
	dir, _, _ := m.modelDir(lang)
	return Paths{
		Wasm:  m.wasmPath(),
		LID:   m.lidPath(),
		VAD:   m.vadPath(),
		Model: filepath.Join(dir, spec.File),
	}, nil
}

// InstallEngine downloads the pinned Wasm, TinyLID and VAD files.
func (m *Manager) InstallEngine(ctx context.Context, progress func(Progress)) error {
	if !m.mu.TryLock() {
		return ErrBusy
	}
	defer m.mu.Unlock()
	if m.EngineInstalled() {
		if progress != nil {
			progress(Progress{})
		}
		return nil
	}
	total := m.catalog.Wasm.Size + m.catalog.TinyLID.Size + m.catalog.VAD.Size
	mp := &progressWriter{total: total, fn: progress}
	if err := os.MkdirAll(m.root, 0o755); err != nil {
		return err
	}
	return m.installEngine(ctx, mp)
}

// InstallModel downloads the pinned model file for one language.
func (m *Manager) InstallModel(ctx context.Context, lang string, progress func(Progress)) error {
	if _, ok := m.catalog.Models[lang]; !ok {
		return ErrLanguage
	}
	if !m.mu.TryLock() {
		return ErrBusy
	}
	defer m.mu.Unlock()
	if m.ModelInstalled(lang) {
		if progress != nil {
			progress(Progress{})
		}
		return nil
	}
	_, spec, _ := m.modelDir(lang)
	mp := &progressWriter{total: spec.Model.Size, fn: progress}
	if err := os.MkdirAll(m.root, 0o755); err != nil {
		return err
	}
	return m.installModel(ctx, lang, spec, mp)
}

// DeleteEngine removes the shared engine files.
func (m *Manager) DeleteEngine() error {
	if !m.mu.TryLock() {
		return ErrBusy
	}
	defer m.mu.Unlock()
	return os.RemoveAll(m.wasmDir())
}

// DeleteModel removes one language model.
func (m *Manager) DeleteModel(lang string) error {
	dir, _, err := m.modelDir(lang)
	if err != nil {
		return err
	}
	if !m.mu.TryLock() {
		return ErrBusy
	}
	defer m.mu.Unlock()
	return os.RemoveAll(dir)
}
