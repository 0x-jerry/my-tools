package audio

import (
	"io"
	"sync"
	"testing"
)

type fakeClip struct {
	mu       sync.Mutex
	playing  bool
	stopped  bool
	closed   bool
	onEnd    func()
	endCalls int
}

func (c *fakeClip) Play() {
	c.mu.Lock()
	c.playing = true
	c.mu.Unlock()
}
func (c *fakeClip) Stop() {
	c.mu.Lock()
	c.stopped = true
	c.mu.Unlock()
}
func (c *fakeClip) Close() {
	c.mu.Lock()
	c.closed = true
	c.mu.Unlock()
}
func (c *fakeClip) OnEnd(fn func()) func() {
	c.mu.Lock()
	c.onEnd = fn
	c.mu.Unlock()
	return func() {
		c.mu.Lock()
		if c.endCalls == 0 {
			c.endCalls++
		}
		c.mu.Unlock()
	}
}
func (c *fakeClip) finish() {
	c.mu.Lock()
	fn := c.onEnd
	c.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func TestPlayerPlayEndStopReplace(t *testing.T) {
	var clips []*fakeClip
	p := &Player{openClip: func(io.ReadSeeker) (clipPlayer, error) {
		c := &fakeClip{}
		clips = append(clips, c)
		return c, nil
	}}
	done := make(chan struct{}, 2)
	if err := p.Play([]byte("one"), func() { done <- struct{}{} }); err != nil {
		t.Fatal(err)
	}
	if len(clips) != 1 || !clips[0].playing {
		t.Fatal("first clip not playing")
	}
	if err := p.Play([]byte("two"), func() { done <- struct{}{} }); err != nil {
		t.Fatal(err)
	}
	if !clips[0].stopped || !clips[0].closed {
		t.Fatal("old clip not stopped")
	}
	if len(clips) != 2 || !clips[1].playing {
		t.Fatal("second clip not playing")
	}
	clips[1].finish()
	select {
	case <-done:
	default:
		t.Fatal("end callback not called")
	}
	clips[1].finish()
	select {
	case <-done:
		t.Fatal("end callback called twice")
	default:
	}
	p.Stop()
	clips[1].finish()
	select {
	case <-done:
		t.Fatal("stale callback called after stop")
	default:
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
}
