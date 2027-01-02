package tinyasr

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strings"

	"my-tools/tools/asr/adapter"
	tinyasrlocales "my-tools/tools/asr/adapter/tinyasr/locales"
	asrlocales "my-tools/tools/asr/locales"
	"my-tools/tools_kit/downloader"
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
	root    string
	catalog Catalog
	dl      *downloader.Manager
}

type legacyMarker struct {
	WasmSHA  string `json:"wasmSha,omitempty"`
	LIDSHA   string `json:"lidSha,omitempty"`
	VADSHA   string `json:"vadSha,omitempty"`
	ModelSHA string `json:"modelSha,omitempty"`
}

func NewManager(dataDir string, catalog Catalog) *Manager {
	root := filepath.Join(dataDir, "asr")
	m := &Manager{root: root, catalog: catalog}
	resources := []downloader.Resource{m.engineResource()}
	for _, lang := range catalog.Languages() {
		if spec, ok := catalog.Models[lang]; ok {
			resources = append(resources, m.modelResource(lang, spec))
		}
	}
	m.dl = downloader.NewManager(root, resources)
	return m
}

func (m *Manager) SetClient(c *http.Client) { m.dl.SetClient(c) }

func (m *Manager) Catalog() Catalog { return m.catalog }

func (m *Manager) wasmDir() string {
	return filepath.Join(m.root, "wasm", downloader.ShortHash(m.catalog.Wasm.SHA256))
}

func (m *Manager) modelDir(lang string) (string, ModelSpec, error) {
	spec, ok := m.catalog.Models[lang]
	if !ok {
		return "", ModelSpec{}, adapter.ErrLanguage
	}
	return filepath.Join(m.root, "models", lang+"-"+downloader.ShortHash(spec.Model.SHA256)), spec, nil
}

func (m *Manager) wasmPath() string { return filepath.Join(m.wasmDir(), "tinyasr.wasm") }
func (m *Manager) lidPath() string  { return filepath.Join(m.wasmDir(), "tinylid.bin") }
func (m *Manager) vadPath() string  { return filepath.Join(m.wasmDir(), "vad.onnx") }

func (m *Manager) engineResource() downloader.Resource {
	return downloader.Resource{
		ID:   AssetEngine,
		Name: func(locale string) string { return asrlocales.In(localeKey(locale)).AsrEngineLabel(DefaultSpec().Name) },
		Hash: m.catalog.Wasm.SHA256,
		Dir:  filepath.Join("wasm", downloader.ShortHash(m.catalog.Wasm.SHA256)),
		Files: []downloader.File{
			{Name: "tinyasr.wasm", Spec: m.catalog.Wasm},
			{Name: "tinylid.bin", Spec: m.catalog.TinyLID, Gzip: true, UnpackLimit: 32 << 20},
			{Name: "vad.onnx", Spec: m.catalog.VAD, Gzip: true, UnpackLimit: 32 << 20},
		},
		Adopt: m.adoptEngine,
	}
}

func (m *Manager) modelResource(lang string, spec ModelSpec) downloader.Resource {
	dir := filepath.Join("models", lang+"-"+downloader.ShortHash(spec.Model.SHA256))
	return downloader.Resource{
		ID: ModelAssetID(lang),
		Name: func(locale string) string {
			return asrlocales.In(localeKey(locale)).AsrModelTitle(languageName(localeKey(locale), lang))
		},
		Hash: spec.Model.SHA256,
		Dir:  dir,
		Files: []downloader.File{
			{Name: spec.File, Spec: spec.Model, Gzip: true, UnpackLimit: 160 << 20},
		},
		Adopt: func(dir string) bool { return m.adoptModel(dir, spec) },
	}
}

func (m *Manager) adoptEngine(dir string) bool {
	var got legacyMarker
	if !downloader.ReadMarker(dir, &got) {
		return false
	}
	return got.WasmSHA == m.catalog.Wasm.SHA256 && got.LIDSHA == m.catalog.TinyLID.SHA256 &&
		got.VADSHA == m.catalog.VAD.SHA256 &&
		downloader.FileHasSize(m.wasmPath(), m.catalog.Wasm.Size) &&
		downloader.FileNonEmpty(m.lidPath()) && downloader.FileNonEmpty(m.vadPath())
}

func (m *Manager) adoptModel(dir string, spec ModelSpec) bool {
	var got legacyMarker
	if !downloader.ReadMarker(dir, &got) {
		return false
	}
	return got.ModelSHA == spec.Model.SHA256 && downloader.FileNonEmpty(filepath.Join(dir, spec.File))
}

func (m *Manager) EngineInstalled() bool {
	return m.dl.Installed(AssetEngine)
}

func (m *Manager) ModelInstalled(lang string) bool {
	if _, ok := m.catalog.Models[lang]; !ok {
		return false
	}
	return m.dl.Installed(ModelAssetID(lang))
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
	if m.EngineInstalled() {
		if progress != nil {
			progress(adapter.Progress{})
		}
		return nil
	}
	err := m.dl.Install(ctx, AssetEngine, func(st downloader.State) {
		if progress != nil {
			progress(adapter.Progress{Downloaded: st.Downloaded, Total: st.Total})
		}
	})
	if errors.Is(err, downloader.ErrBusy) {
		return adapter.ErrBusy
	}
	return err
}

func (m *Manager) InstallModel(ctx context.Context, lang string, progress func(adapter.Progress)) error {
	if _, ok := m.catalog.Models[lang]; !ok {
		return adapter.ErrLanguage
	}
	if m.ModelInstalled(lang) {
		if progress != nil {
			progress(adapter.Progress{})
		}
		return nil
	}
	err := m.dl.Install(ctx, ModelAssetID(lang), func(st downloader.State) {
		if progress != nil {
			progress(adapter.Progress{Downloaded: st.Downloaded, Total: st.Total})
		}
	})
	if errors.Is(err, downloader.ErrBusy) {
		return adapter.ErrBusy
	}
	return err
}

func (m *Manager) DeleteEngine() error {
	if err := m.dl.Delete(AssetEngine); err != nil {
		if errors.Is(err, downloader.ErrBusy) {
			return adapter.ErrBusy
		}
		return err
	}
	return nil
}

func (m *Manager) DeleteModel(lang string) error {
	if _, _, err := m.modelDir(lang); err != nil {
		return err
	}
	if err := m.dl.Delete(ModelAssetID(lang)); err != nil {
		if errors.Is(err, downloader.ErrBusy) {
			return adapter.ErrBusy
		}
		return err
	}
	return nil
}

func (m *Manager) Downloader() *downloader.Manager { return m.dl }

func localeKey(locale string) string {
	if strings.HasPrefix(locale, "en") {
		return "en"
	}
	return "zh-Hans"
}

func languageName(locale, code string) string {
	m := tinyasrlocales.In(locale)
	switch code {
	case "zh":
		return m.LanguageZh()
	case "en":
		return m.LanguageEn()
	default:
		return code
	}
}
