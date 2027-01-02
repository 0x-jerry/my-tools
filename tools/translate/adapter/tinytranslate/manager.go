package tinytranslate

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"my-tools/tools/translate/adapter"
	"my-tools/tools_kit/downloader"
)

type Manager struct {
	root    string
	catalog Catalog
	dl      *downloader.Manager
}

type legacyMarker struct {
	GitSHA1 string `json:"gitSha1"`
	Size    int64  `json:"size"`
}

const wasmID = "wasm"

func NewManager(dataDir string, catalog Catalog) *Manager {
	root := filepath.Join(dataDir, "translate", "tinytranslate")
	m := &Manager{root: root, catalog: catalog}
	m.dl = downloader.NewManager(root, m.resources())
	return m
}

func (m *Manager) SetClient(c *http.Client) { m.dl.SetClient(c) }

func (m *Manager) resources() []downloader.Resource {
	out := []downloader.Resource{
		m.resource(wasmID, "wasm-"+downloader.ShortHash(m.catalog.Wasm.GitSHA1), "tinytranslate.wasm", m.catalog.Wasm, false, staticName("TinyTranslate")),
		m.resource(AssetCore, "core-"+downloader.ShortHash(m.catalog.Core.GitSHA1), CoreFile, m.catalog.Core, true, staticName("core")),
	}
	for _, lang := range m.catalog.Languages {
		req, _ := m.catalog.languageRequirement(lang.Code)
		files := make([]downloader.File, len(req.files))
		for i, rf := range req.files {
			files[i] = m.file(rf.name, rf.file, true)
		}
		out = append(out, downloader.Resource{
			ID:    req.asset.ID,
			Name:  packName(lang.Name, "模型包", "model pack"),
			Hash:  lang.Lang.GitSHA1,
			Dir:   req.key,
			Files: files,
			Adopt: m.adoptLanguage(lang),
		})
	}
	return out
}

func (m *Manager) file(name string, spec FileSpec, gzip bool) downloader.File {
	f := downloader.File{
		Name: name,
		Spec: downloader.Spec{URL: spec.URL, Size: spec.Size, GitSHA1: spec.GitSHA1},
		Gzip: gzip,
	}
	if gzip {
		f.UnpackLimit = maxUnpack
	}
	return f
}

func (m *Manager) resource(id, dir, name string, file FileSpec, gzip bool, display func(locale string) string) downloader.Resource {
	return downloader.Resource{
		ID:    id,
		Name:  display,
		Hash:  file.GitSHA1,
		Dir:   dir,
		Files: []downloader.File{m.file(name, file, gzip)},
		Adopt: m.adopt(file, name),
	}
}

func (m *Manager) adopt(file FileSpec, name string) func(string) bool {
	return func(dir string) bool {
		var got legacyMarker
		if !downloader.ReadMarker(dir, &got) {
			return false
		}
		if got.GitSHA1 != file.GitSHA1 || got.Size <= 0 {
			return false
		}
		info, err := os.Stat(filepath.Join(dir, name))
		return err == nil && !info.IsDir() && info.Size() == got.Size
	}
}

func (m *Manager) adoptLanguage(lang languageSpec) func(string) bool {
	req, _ := m.catalog.languageRequirement(lang.Code)
	legacyDirs := []string{
		filepath.Join(m.root, "lang-"+lang.Code+"-"+downloader.ShortHash(lang.Lang.GitSHA1)),
		filepath.Join(m.root, "in-"+lang.Code+"-"+downloader.ShortHash(lang.In.GitSHA1)),
		filepath.Join(m.root, "out-"+lang.Code+"-"+downloader.ShortHash(lang.Out.GitSHA1)),
	}
	return func(dir string) bool {
		for i, rf := range req.files {
			if !m.adopt(rf.file, rf.name)(legacyDirs[i]) {
				return false
			}
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return false
		}
		for i, rf := range req.files {
			src := filepath.Join(legacyDirs[i], rf.name)
			dst := filepath.Join(dir, rf.name)
			if src == dst {
				continue
			}
			if err := os.Rename(src, dst); err != nil {
				return false
			}
			_ = os.RemoveAll(legacyDirs[i])
		}
		return true
	}
}

func (m *Manager) WasmPath() (string, error) {
	dir := filepath.Join(m.root, "wasm-"+downloader.ShortHash(m.catalog.Wasm.GitSHA1))
	path := filepath.Join(dir, "tinytranslate.wasm")
	if !m.dl.Installed(wasmID) {
		return "", adapter.ErrIncomplete
	}
	return path, nil
}

func (m *Manager) filePath(req requirement, index int) string {
	return filepath.Join(m.root, req.key, req.files[index].name)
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
		if m.dl.Installed(req.asset.ID) {
			continue
		}
		plan.Missing = append(plan.Missing, req.asset)
		plan.Bytes += req.asset.Bytes
	}
	return plan, nil
}

func (m *Manager) InstallAsset(ctx context.Context, id string, progress func(adapter.Progress)) error {
	if id == "engine" {
		id = wasmID
	}
	err := m.dl.Install(ctx, id, func(st downloader.State) {
		if progress != nil {
			progress(adapter.Progress{Downloaded: st.Downloaded, Total: st.Total})
		}
	})
	if errors.Is(err, downloader.ErrBusy) {
		return adapter.ErrBusy
	}
	return err
}

func (m *Manager) Install(ctx context.Context, from, to string, progress func(adapter.Progress)) error {
	reqs, err := m.catalog.requirements(from, to)
	if err != nil {
		return err
	}
	type job struct {
		id   string
		size int64
	}
	var jobs []job
	if _, err := m.WasmPath(); err != nil {
		jobs = append(jobs, job{wasmID, m.catalog.Wasm.Size})
	}
	for _, req := range reqs {
		if m.dl.Installed(req.asset.ID) {
			continue
		}
		jobs = append(jobs, job{req.asset.ID, req.asset.Bytes})
	}
	if len(jobs) == 0 {
		if progress != nil {
			progress(adapter.Progress{})
		}
		return nil
	}
	var total int64
	for _, j := range jobs {
		total += j.size
	}
	var wg sync.WaitGroup
	var errMu sync.Mutex
	var firstErr error
	var pmu sync.Mutex
	done := make([]int64, len(jobs))
	var totalDone int64
	for i := range jobs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			j := jobs[i]
			err := m.dl.Install(ctx, j.id, func(st downloader.State) {
				pmu.Lock()
				totalDone += st.Downloaded - done[i]
				done[i] = st.Downloaded
				d := totalDone
				if progress != nil {
					progress(adapter.Progress{Downloaded: d, Total: total})
				}
				pmu.Unlock()
			})
			if err != nil {
				if errors.Is(err, downloader.ErrBusy) {
					err = adapter.ErrBusy
				}
				errMu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				errMu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if firstErr != nil {
		return firstErr
	}
	if progress != nil {
		pmu.Lock()
		if totalDone != total {
			progress(adapter.Progress{Downloaded: total, Total: total})
		}
		pmu.Unlock()
	}
	return nil
}

func (m *Manager) DeleteAll() error {
	if err := m.dl.DeleteAll(); err != nil {
		if errors.Is(err, downloader.ErrBusy) {
			return adapter.ErrBusy
		}
		return err
	}
	return nil
}

func (m *Manager) Paths(from, to string) (wasm string, files []string, err error) {
	if !m.catalog.supports(from, to) {
		return "", nil, adapter.ErrUnsupported
	}
	wasm, err = m.WasmPath()
	if err != nil {
		return "", nil, err
	}
	coreReq := m.catalog.coreRequirement()
	srcReq, _ := m.catalog.languageRequirement(from)
	dstReq, _ := m.catalog.languageRequirement(to)
	for _, req := range []requirement{coreReq, srcReq, dstReq} {
		if !m.dl.Installed(req.asset.ID) {
			return "", nil, adapter.ErrIncomplete
		}
	}
	files = []string{
		m.filePath(coreReq, 0),
		m.filePath(srcReq, packLang),
		m.filePath(srcReq, packIn),
		m.filePath(dstReq, packLang),
		m.filePath(dstReq, packOut),
	}
	return wasm, files, nil
}

func (m *Manager) Downloader() *downloader.Manager { return m.dl }

func staticName(name string) func(string) string {
	return func(string) string { return name }
}

func packName(language, zhSuffix, enSuffix string) func(string) string {
	return func(locale string) string {
		if strings.HasPrefix(locale, "en") {
			return language + " " + enSuffix
		}
		return language + " " + zhSuffix
	}
}
