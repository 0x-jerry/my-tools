package downloader

import "context"

func initialState(r Resource) State {
	st := State{ID: r.ID, Hash: r.Hash, Status: StatusMissing, Total: totalBytes(r)}
	st.Files = make([]FileState, len(r.Files))
	for i, f := range r.Files {
		st.Files[i] = FileState{
			Name:   f.Name,
			Hash:   specHash(f.Spec),
			Status: StatusMissing,
			Total:  f.Spec.Size,
		}
	}
	return st
}

func installedState(r Resource) State {
	st := initialState(r)
	st.Status = StatusInstalled
	st.Downloaded = st.Total
	for i := range st.Files {
		st.Files[i].Status = StatusInstalled
		st.Files[i].Downloaded = st.Files[i].Total
	}
	return st
}

func downloadingState(r Resource, total int64) State {
	st := initialState(r)
	st.Status = StatusDownloading
	st.Total = total
	return st
}

func failedState(r Resource, err error, file int) State {
	st := initialState(r)
	st.Status = StatusFailed
	st.Err = err
	if file >= 0 && file < len(st.Files) {
		st.Files[file].Status = StatusFailed
		st.Files[file].Err = err
	}
	return st
}

func cloneState(st State) State {
	if len(st.Files) > 0 {
		st.Files = append([]FileState(nil), st.Files...)
	}
	return st
}

func specHash(spec Spec) string {
	if spec.SHA256 != "" {
		return spec.SHA256
	}
	return spec.GitSHA1
}

func (m *Manager) State(id string) State {
	if m.initErr != nil {
		return State{ID: id, Status: StatusMissing, Err: m.initErr}
	}
	e, ok := m.entries[id]
	if !ok {
		return State{ID: id, Status: StatusMissing}
	}
	m.mu.Lock()
	st := e.state
	m.mu.Unlock()
	if st.Status != StatusDownloading {
		installed := m.resourceInstalled(e)
		if installed && st.Status != StatusInstalled {
			st = m.update(e, func(s *State) {
				*s = installedState(e.res)
			})
		} else if !installed && st.Status == StatusInstalled {
			st = m.update(e, func(s *State) {
				*s = initialState(e.res)
			})
		}
	}
	return cloneState(st)
}

func (m *Manager) States() []State {
	out := make([]State, 0, len(m.order))
	for _, id := range m.order {
		out = append(out, m.State(id))
	}
	return out
}

func (m *Manager) Installed(id string) bool {
	return m.State(id).Status == StatusInstalled
}

func (m *Manager) Subscribe(fn func()) func() {
	m.mu.Lock()
	id := m.nextID
	m.nextID++
	m.listener[id] = fn
	m.mu.Unlock()
	return func() {
		m.mu.Lock()
		delete(m.listener, id)
		m.mu.Unlock()
	}
}

func (m *Manager) begin(e *entry, cancel context.CancelFunc, total int64) error {
	m.mu.Lock()
	if m.clearing {
		m.mu.Unlock()
		return ErrBusy
	}
	e.cancel = cancel
	e.state = downloadingState(e.res, total)
	ls := m.listenersLocked()
	m.mu.Unlock()
	notify(ls)
	return nil
}

func (m *Manager) finish(e *entry, st State) State {
	m.mu.Lock()
	e.cancel = nil
	e.state = cloneState(st)
	out := cloneState(st)
	ls := m.listenersLocked()
	m.mu.Unlock()
	notify(ls)
	return out
}

func (m *Manager) update(e *entry, fn func(*State)) State {
	m.mu.Lock()
	fn(&e.state)
	st := cloneState(e.state)
	ls := m.listenersLocked()
	m.mu.Unlock()
	notify(ls)
	return st
}

func (m *Manager) listenersLocked() []func() {
	ls := make([]func(), 0, len(m.listener))
	for _, fn := range m.listener {
		ls = append(ls, fn)
	}
	return ls
}

func notify(ls []func()) {
	for _, fn := range ls {
		fn()
	}
}

func (m *Manager) Name(id, locale string) string {
	if m.initErr != nil {
		return ""
	}
	e, ok := m.entries[id]
	if !ok {
		return ""
	}
	if e.res.Name != nil {
		return e.res.Name(locale)
	}
	return e.res.ID
}
