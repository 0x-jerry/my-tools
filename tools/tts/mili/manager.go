package mili

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	ttslocales "my-tools/tools/tts/locales"
	"my-tools/tools_kit/downloader"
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
	root    string
	catalog Catalog
	dl      *downloader.Manager
}

type legacyMarker struct {
	WasmSHA  string            `json:"wasmSha"`
	YomiSHA  string            `json:"yomiSha"`
	TrunkSHA string            `json:"trunkSha"`
	Films    map[string]string `json:"films"`
}

const engineID = "engine"

func NewManager(dataDir string, catalog Catalog) *Manager {
	root := filepath.Join(dataDir, "tts")
	m := &Manager{root: root, catalog: catalog}
	m.dl = downloader.NewManager(root, m.resources())
	return m
}

func (m *Manager) SetClient(c *http.Client) { m.dl.SetClient(c) }

func (m *Manager) Catalog() Catalog { return m.catalog }

func (m *Manager) TotalBytes() int64 { return m.catalog.TotalBytes() }

func (m *Manager) engineDir() string {
	return "engine-" + downloader.ShortHash(m.catalog.Wasm.SHA256)
}

func (m *Manager) voiceDir(v VoiceSpec) string {
	return filepath.Join("voices", v.ID+"-"+downloader.ShortHash(v.Film.SHA256))
}

func (m *Manager) resources() []downloader.Resource {
	out := []downloader.Resource{m.engineResource()}
	for _, v := range m.catalog.Voices {
		out = append(out, m.voiceResource(v))
	}
	return out
}

func (m *Manager) engineResource() downloader.Resource {
	return downloader.Resource{
		ID:   engineID,
		Name: engineName,
		Hash: m.catalog.Wasm.SHA256,
		Dir:  m.engineDir(),
		Files: []downloader.File{
			{Name: "mili.wasm", Spec: spec(m.catalog.Wasm)},
			{Name: "yomi.gguf", Spec: spec(m.catalog.Yomi)},
			{Name: "trunk.gguf", Spec: spec(m.catalog.Trunk)},
		},
		Adopt: m.adoptEngine,
	}
}

func (m *Manager) voiceResource(v VoiceSpec) downloader.Resource {
	return downloader.Resource{
		ID:    voiceAssetID(v.ID),
		Name:  voiceName(v),
		Hash:  v.Film.SHA256,
		Dir:   m.voiceDir(v),
		Files: []downloader.File{{Name: v.ID + ".film.gguf", Spec: spec(v.Film)}},
		Adopt: m.adoptVoice(v),
	}
}

func voiceAssetID(id string) string { return "voice:" + id }

func spec(f FileSpec) downloader.Spec {
	return downloader.Spec{URL: f.URL, Size: f.Size, SHA256: f.SHA256}
}

func (m *Manager) adoptEngine(dir string) bool {
	var got legacyMarker
	if !downloader.ReadMarker(dir, &got) {
		return false
	}
	if got.WasmSHA != m.catalog.Wasm.SHA256 || got.YomiSHA != m.catalog.Yomi.SHA256 || got.TrunkSHA != m.catalog.Trunk.SHA256 {
		return false
	}
	return downloader.FileHasSize(filepath.Join(dir, "mili.wasm"), m.catalog.Wasm.Size) &&
		downloader.FileHasSize(filepath.Join(dir, "yomi.gguf"), m.catalog.Yomi.Size) &&
		downloader.FileHasSize(filepath.Join(dir, "trunk.gguf"), m.catalog.Trunk.Size)
}

func (m *Manager) adoptVoice(v VoiceSpec) func(string) bool {
	return func(dir string) bool {
		src := filepath.Join(m.root, m.engineDir(), v.ID+".film.gguf")
		if !downloader.FileHasSize(src, v.Film.Size) {
			return false
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return false
		}
		dst := filepath.Join(dir, v.ID+".film.gguf")
		if err := os.Rename(src, dst); err != nil {
			return false
		}
		return true
	}
}

func (m *Manager) EngineInstalled() bool {
	return m.dl.Installed(engineID)
}

func (m *Manager) VoiceInstalled(id string) bool {
	if _, ok := m.catalog.Voice(id); !ok {
		return false
	}
	return m.dl.Installed(voiceAssetID(id))
}

func (m *Manager) Installed(voice string) bool {
	return m.EngineInstalled() && m.VoiceInstalled(voice)
}

func (m *Manager) Paths() (Paths, error) {
	if !m.EngineInstalled() {
		return Paths{}, ErrIncomplete
	}
	engineDir := filepath.Join(m.root, m.engineDir())
	adapters := make(map[string]string)
	for _, v := range m.catalog.Voices {
		if !m.VoiceInstalled(v.ID) {
			continue
		}
		adapters[v.ID] = filepath.Join(m.root, m.voiceDir(v), v.ID+".film.gguf")
	}
	if len(adapters) == 0 {
		return Paths{}, ErrIncomplete
	}
	return Paths{
		Wasm:     filepath.Join(engineDir, "mili.wasm"),
		Yomi:     filepath.Join(engineDir, "yomi.gguf"),
		Trunk:    filepath.Join(engineDir, "trunk.gguf"),
		Adapters: adapters,
	}, nil
}

func (m *Manager) InstallAsset(ctx context.Context, id string, progress func(downloaded, total int64)) error {
	err := m.dl.Install(ctx, id, func(st downloader.State) {
		if progress != nil {
			progress(st.Downloaded, st.Total)
		}
	})
	if errors.Is(err, downloader.ErrBusy) {
		return ErrBusy
	}
	return err
}

func (m *Manager) CancelAsset(id string) bool { return m.dl.Cancel(id) }

func (m *Manager) States() []downloader.State { return m.dl.States() }

func (m *Manager) Subscribe(fn func()) func() { return m.dl.Subscribe(fn) }

func (m *Manager) DeleteAsset(id string) error {
	if err := m.dl.Delete(id); err != nil {
		if errors.Is(err, downloader.ErrBusy) {
			return ErrBusy
		}
		return err
	}
	return nil
}

func (m *Manager) Downloader() *downloader.Manager { return m.dl }

func engineName(locale string) string {
	return ttslocales.In(localeKey(locale)).TtsEngineName()
}

func voiceName(v VoiceSpec) func(string) string {
	return func(locale string) string {
		m := ttslocales.In(localeKey(locale))
		switch v.ID {
		case "suqing":
			return m.TtsVoiceSuqing()
		case "linxi":
			return m.TtsVoiceLinxi()
		case "luchuan":
			return m.TtsVoiceLuchuan()
		default:
			return v.Name
		}
	}
}

func localeKey(locale string) string {
	if strings.HasPrefix(locale, "en") {
		return "en"
	}
	return "zh-Hans"
}
