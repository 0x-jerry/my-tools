package audio

import (
	"bytes"
	"io"
	"sync"

	mygoaudio "github.com/egoist/mygo/audio"
)

type clipPlayer interface {
	Play()
	Stop()
	Close()
	OnEnd(func()) func()
}

type clipOpener func(io.ReadSeeker) (clipPlayer, error)

func openClip(r io.ReadSeeker) (clipPlayer, error) {
	return mygoaudio.OpenStream(r)
}

type Player struct {
	mu          sync.Mutex
	current     clipPlayer
	currentOff  func()
	currentDone func()
	openClip    clipOpener
}

func NewPlayer() *Player {
	return &Player{openClip: openClip}
}

func (p *Player) Play(wav []byte, onDone func()) error {
	opener := p.openClip
	if opener == nil {
		opener = openClip
	}
	clip, err := opener(bytes.NewReader(wav))
	if err != nil {
		return err
	}
	p.mu.Lock()
	old := p.detachLocked()
	p.current = clip
	p.currentDone = onDone
	p.currentOff = clip.OnEnd(func() { p.finished(clip) })
	p.mu.Unlock()
	if old != nil {
		old.Stop()
		old.Close()
	}
	clip.Play()
	return nil
}

func (p *Player) Stop() {
	p.mu.Lock()
	old := p.detachLocked()
	p.mu.Unlock()
	if old != nil {
		old.Stop()
		old.Close()
	}
}

func (p *Player) Close() error {
	p.Stop()
	return nil
}

func (p *Player) detachLocked() clipPlayer {
	old := p.current
	off := p.currentOff
	p.current = nil
	p.currentOff = nil
	p.currentDone = nil
	if off != nil {
		off()
	}
	return old
}

func (p *Player) finished(clip clipPlayer) {
	p.mu.Lock()
	if p.current != clip {
		p.mu.Unlock()
		return
	}
	done := p.currentDone
	off := p.currentOff
	p.current = nil
	p.currentOff = nil
	p.currentDone = nil
	p.mu.Unlock()
	if off != nil {
		off()
	}
	clip.Close()
	if done != nil {
		done()
	}
}
