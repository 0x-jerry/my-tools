//go:generate go tool mygo generate .

package downloader

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
)

type entry struct {
	res    Resource
	lock   sync.Mutex
	state  State
	cancel context.CancelFunc
}

type Manager struct {
	root     string
	initErr  error
	fetcher  *Downloader
	order    []string
	entries  map[string]*entry
	mu       sync.Mutex
	clearing bool
	listener map[int]func()
	nextID   int
}

func NewManager(root string, resources []Resource) *Manager {
	m := &Manager{
		root:     root,
		fetcher:  NewDownloader(),
		entries:  map[string]*entry{},
		listener: map[int]func(){},
	}
	if root == "" {
		m.initErr = fmt.Errorf("%w: empty root", ErrInvalid)
		return m
	}
	dirs := map[string]string{}
	for _, raw := range resources {
		r, err := normalizeResource(raw)
		if err != nil {
			m.initErr = err
			return m
		}
		if _, ok := m.entries[r.ID]; ok {
			m.initErr = fmt.Errorf("%w: duplicate id %s", ErrInvalid, r.ID)
			return m
		}
		if other, ok := dirs[r.Dir]; ok {
			m.initErr = fmt.Errorf("%w: resources %s and %s share dir", ErrInvalid, other, r.ID)
			return m
		}
		dirs[r.Dir] = r.ID
		e := &entry{res: r}
		e.state = initialState(r)
		m.entries[r.ID] = e
		m.order = append(m.order, r.ID)
	}
	for _, id := range m.order {
		e := m.entries[id]
		m.removeStaleStaging(e)
		if m.resourceInstalled(e) {
			e.state = installedState(e.res)
		}
	}
	return m
}

func (m *Manager) SetClient(c *http.Client) {
	m.fetcher.SetClient(c)
}

func normalizeResource(r Resource) (Resource, error) {
	if err := validateResource(r); err != nil {
		return Resource{}, err
	}
	dir, _ := cleanRelative(r.Dir)
	r.Dir = dir
	files := make([]File, len(r.Files))
	for i, f := range r.Files {
		name, _ := cleanRelative(f.Name)
		f.Name = name
		files[i] = f
	}
	r.Files = files
	return r, nil
}

func totalBytes(r Resource) int64 {
	var total int64
	for _, f := range r.Files {
		total += f.Spec.Size
	}
	return total
}

func (m *Manager) dir(r Resource) string {
	return filepath.Join(m.root, r.Dir)
}

func (m *Manager) resourceInstalled(e *entry) bool {
	dir := m.dir(e.res)
	if verifyResourceMarker(dir, e.res) {
		return true
	}
	if e.res.Adopt != nil && e.res.Adopt(dir) {
		return writeResourceMarker(dir, e.res) == nil
	}
	return false
}

func (m *Manager) removeStaleStaging(e *entry) {
	parent := filepath.Dir(m.dir(e.res))
	prefix := ".tmp-" + safeID(e.res.ID) + "-"
	entries, err := os.ReadDir(parent)
	if err != nil {
		return
	}
	for _, item := range entries {
		if item.IsDir() && len(item.Name()) >= len(prefix) && item.Name()[:len(prefix)] == prefix {
			_ = os.RemoveAll(filepath.Join(parent, item.Name()))
		}
	}
}

func safeID(id string) string {
	out := make([]rune, 0, len(id))
	for _, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			out = append(out, r)
		} else {
			out = append(out, '_')
		}
	}
	return string(out)
}

func (m *Manager) Install(ctx context.Context, id string, progress func(State)) error {
	if m.initErr != nil {
		return m.initErr
	}
	e, ok := m.entries[id]
	if !ok {
		return ErrUnknown
	}
	if !e.lock.TryLock() {
		return ErrBusy
	}
	defer e.lock.Unlock()
	total := totalBytes(e.res)
	if m.resourceInstalled(e) {
		st := m.update(e, func(s *State) {
			*s = installedState(e.res)
		})
		if progress != nil {
			progress(st)
		}
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	if err := m.begin(e, cancel, total); err != nil {
		return err
	}
	failedFile, err := m.installLocked(ctx, e, total, progress)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			m.finish(e, initialState(e.res))
		} else {
			m.finish(e, failedState(e.res, err, failedFile))
		}
		return err
	}
	st := m.finish(e, installedState(e.res))
	if progress != nil {
		progress(st)
	}
	return nil
}

func (m *Manager) installLocked(ctx context.Context, e *entry, total int64, progress func(State)) (int, error) {
	if err := ctx.Err(); err != nil {
		return -1, err
	}
	final := m.dir(e.res)
	parent := filepath.Dir(final)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return -1, err
	}
	staging, err := os.MkdirTemp(parent, ".tmp-"+safeID(e.res.ID)+"-")
	if err != nil {
		return -1, err
	}
	defer os.RemoveAll(staging)
	var done int64
	for i, f := range e.res.Files {
		if err := ctx.Err(); err != nil {
			return -1, err
		}
		dest := filepath.Join(staging, f.Name)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return i, err
		}
		m.update(e, func(s *State) {
			fs := &s.Files[i]
			fs.Status = StatusDownloading
			fs.Downloaded = 0
			fs.Total = f.Spec.Size
			fs.Err = nil
		})
		base := done
		cb := func(n int64) {
			st := m.update(e, func(s *State) {
				s.Downloaded = base + n
				s.Total = total
				fs := &s.Files[i]
				fs.Status = StatusDownloading
				fs.Downloaded = n
				fs.Total = f.Spec.Size
				fs.Err = nil
			})
			if progress != nil {
				progress(st)
			}
		}
		if f.Gzip {
			err = m.fetcher.DownloadGzip(ctx, f.Spec, dest, f.UnpackLimit, cb)
		} else {
			err = m.fetcher.Download(ctx, f.Spec, dest, cb)
		}
		if err != nil {
			return i, fmt.Errorf("downloader: %s: %w", f.Name, err)
		}
		info, err := os.Stat(dest)
		if err != nil {
			return i, err
		}
		if info.IsDir() || info.Size() <= 0 {
			return i, fmt.Errorf("downloader: %s: invalid file size", f.Name)
		}
		done += f.Spec.Size
		st := m.update(e, func(s *State) {
			s.Downloaded = done
			s.Total = total
			fs := &s.Files[i]
			fs.Status = StatusInstalled
			fs.Downloaded = f.Spec.Size
			fs.Total = f.Spec.Size
			fs.Err = nil
		})
		if progress != nil {
			progress(st)
		}
	}
	if err := ctx.Err(); err != nil {
		return -1, err
	}
	if err := writeResourceMarker(staging, e.res); err != nil {
		return -1, err
	}
	if err := ctx.Err(); err != nil {
		return -1, err
	}
	if err := ReplaceDir(staging, final); err != nil {
		return -1, err
	}
	return -1, nil
}

func (m *Manager) Cancel(id string) bool {
	e, ok := m.entries[id]
	if !ok {
		return false
	}
	m.mu.Lock()
	cancel := e.cancel
	m.mu.Unlock()
	if cancel == nil {
		return false
	}
	cancel()
	return true
}

func (m *Manager) Delete(id string) error {
	if m.initErr != nil {
		return m.initErr
	}
	e, ok := m.entries[id]
	if !ok {
		return ErrUnknown
	}
	if !e.lock.TryLock() {
		return ErrBusy
	}
	defer e.lock.Unlock()
	if err := os.RemoveAll(m.dir(e.res)); err != nil {
		return err
	}
	m.update(e, func(s *State) {
		*s = initialState(e.res)
	})
	return nil
}

func (m *Manager) DeleteAll() error {
	if m.initErr != nil {
		return m.initErr
	}
	m.mu.Lock()
	if m.clearing {
		m.mu.Unlock()
		return ErrBusy
	}
	for _, e := range m.entries {
		if e.cancel != nil {
			m.mu.Unlock()
			return ErrBusy
		}
	}
	m.clearing = true
	m.mu.Unlock()
	locked := make([]*entry, 0, len(m.order))
	release := func() {
		for _, e := range locked {
			e.lock.Unlock()
		}
		m.mu.Lock()
		m.clearing = false
		m.mu.Unlock()
	}
	for _, id := range m.order {
		e := m.entries[id]
		if !e.lock.TryLock() {
			release()
			return ErrBusy
		}
		locked = append(locked, e)
	}
	for _, id := range m.order {
		e := m.entries[id]
		if err := os.RemoveAll(m.dir(e.res)); err != nil {
			release()
			return err
		}
		m.update(e, func(s *State) {
			*s = initialState(e.res)
		})
	}
	release()
	return nil
}
