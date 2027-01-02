package controller

import (
	"context"
	"sync"
	"testing"
	"time"

	"my-tools/tools_kit/downloader"
)

type fakeManager struct {
	mu         sync.Mutex
	assets     map[string]bool
	installing map[string]bool
	cancels    map[string]context.CancelFunc
	install    func(context.Context, string, func(int64, int64)) error
	deleted    map[string]bool
	subs       map[int]func()
	nextSub    int
	total      int64
}

func (m *fakeManager) Installed(voice string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.assets["engine"] && m.assets["voice:"+voice]
}
func (m *fakeManager) TotalBytes() int64 { return m.total }
func (m *fakeManager) States() []downloader.State {
	m.mu.Lock()
	defer m.mu.Unlock()
	ids := []string{"engine", "voice:suqing", "voice:linxi"}
	seen := map[string]bool{}
	for _, id := range ids {
		seen[id] = true
	}
	for id := range m.assets {
		if !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	for id := range m.installing {
		if !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	out := make([]downloader.State, 0, len(ids))
	for _, id := range ids {
		st := downloader.State{ID: id, Total: m.total, Status: downloader.StatusMissing}
		switch {
		case m.installing[id]:
			st.Status = downloader.StatusDownloading
		case m.assets[id]:
			st.Status = downloader.StatusInstalled
			st.Downloaded = st.Total
		}
		out = append(out, st)
	}
	return out
}
func (m *fakeManager) Subscribe(fn func()) func() {
	m.mu.Lock()
	if m.subs == nil {
		m.subs = map[int]func(){}
	}
	id := m.nextSub
	m.nextSub++
	m.subs[id] = fn
	m.mu.Unlock()
	return func() {
		m.mu.Lock()
		delete(m.subs, id)
		m.mu.Unlock()
	}
}
func (m *fakeManager) notify() {
	m.mu.Lock()
	subs := make([]func(), 0, len(m.subs))
	for _, fn := range m.subs {
		subs = append(subs, fn)
	}
	m.mu.Unlock()
	for _, fn := range subs {
		fn()
	}
}
func (m *fakeManager) InstallAsset(ctx context.Context, id string, progress func(int64, int64)) error {
	ctx, cancel := context.WithCancel(ctx)
	m.mu.Lock()
	if m.installing == nil {
		m.installing = map[string]bool{}
	}
	if m.installing[id] {
		m.mu.Unlock()
		cancel()
		return ErrBusy
	}
	if m.cancels == nil {
		m.cancels = map[string]context.CancelFunc{}
	}
	m.installing[id] = true
	m.cancels[id] = cancel
	hook := m.install
	m.mu.Unlock()
	m.notify()
	var err error
	if hook != nil {
		err = hook(ctx, id, progress)
	} else if ctx.Err() == nil {
		if progress != nil {
			progress(m.total/2, m.total)
		}
		m.mu.Lock()
		if m.assets == nil {
			m.assets = map[string]bool{}
		}
		m.assets[id] = true
		m.mu.Unlock()
		if progress != nil {
			progress(m.total, m.total)
		}
	}
	m.mu.Lock()
	delete(m.installing, id)
	delete(m.cancels, id)
	if err == nil && ctx.Err() == nil {
		if m.assets == nil {
			m.assets = map[string]bool{}
		}
		m.assets[id] = true
	}
	cancel()
	m.mu.Unlock()
	m.notify()
	return err
}
func (m *fakeManager) CancelAsset(id string) bool {
	m.mu.Lock()
	cancel := m.cancels[id]
	m.mu.Unlock()
	if cancel == nil {
		return false
	}
	cancel()
	return true
}
func (m *fakeManager) DeleteAsset(id string) error {
	m.mu.Lock()
	if m.installing[id] {
		m.mu.Unlock()
		return downloader.ErrBusy
	}
	if m.deleted == nil {
		m.deleted = map[string]bool{}
	}
	m.deleted[id] = true
	delete(m.assets, id)
	m.mu.Unlock()
	m.notify()
	return nil
}
func (m *fakeManager) markAll() {
	m.mu.Lock()
	m.assets = map[string]bool{"engine": true, "voice:suqing": true, "voice:linxi": true}
	m.mu.Unlock()
	m.notify()
}
func (m *fakeManager) mark(ids ...string) {
	m.mu.Lock()
	if m.assets == nil {
		m.assets = map[string]bool{}
	}
	for _, id := range ids {
		m.assets[id] = true
	}
	m.mu.Unlock()
	m.notify()
}

type fakeEngine struct {
	mu      sync.Mutex
	calls   int
	text    string
	voice   string
	speed   float64
	samples []float32
	rate    int
	err     error
	block   chan struct{}
	started chan struct{}
	closed  bool
}

func (e *fakeEngine) Synthesize(ctx context.Context, text, voice string, speed float64) ([]float32, int, error) {
	e.mu.Lock()
	e.calls++
	e.text, e.voice, e.speed = text, voice, speed
	block, started := e.block, e.started
	samples, rate, err := e.samples, e.rate, e.err
	e.mu.Unlock()
	if started != nil {
		close(started)
	}
	if block != nil {
		<-block
	}
	if err != nil {
		return nil, 0, err
	}
	if samples == nil {
		samples = []float32{0, 0.25, -0.25}
	}
	if rate == 0 {
		rate = 24000
	}
	return samples, rate, nil
}
func (e *fakeEngine) Close() error {
	e.mu.Lock()
	e.closed = true
	e.mu.Unlock()
	return nil
}

type fakePlayer struct {
	mu      sync.Mutex
	wav     []byte
	done    func()
	stopped int
	closed  bool
	playErr error
}

func (p *fakePlayer) Play(wav []byte, onDone func()) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.playErr != nil {
		return p.playErr
	}
	p.wav = append([]byte(nil), wav...)
	p.done = onDone
	return nil
}
func (p *fakePlayer) Stop() {
	p.mu.Lock()
	p.stopped++
	p.done = nil
	p.mu.Unlock()
}
func (p *fakePlayer) Close() error {
	p.mu.Lock()
	p.closed = true
	p.mu.Unlock()
	return nil
}
func (p *fakePlayer) finish() {
	p.mu.Lock()
	done := p.done
	p.done = nil
	p.mu.Unlock()
	if done != nil {
		done()
	}
}

type fixture struct {
	ctrl   *Controller
	mgr    *fakeManager
	engine *fakeEngine
	player *fakePlayer
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{
		mgr:    &fakeManager{total: 100, assets: map[string]bool{}},
		engine: &fakeEngine{},
		player: &fakePlayer{},
	}
	ctrl, err := New(context.Background(), Options{
		Manager: f.mgr,
		NewEngine: func() (Engine, error) {
			return f.engine, nil
		},
		Player: f.player,
		Voices: []VoiceOption{{ID: "suqing", Name: "Suqing"}, {ID: "linxi", Name: "Linxi"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	f.ctrl = ctrl
	t.Cleanup(func() { _ = ctrl.Close() })
	return f
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("condition not met")
}
