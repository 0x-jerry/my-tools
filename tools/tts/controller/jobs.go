package controller

import (
	"context"
	"errors"
	"unicode/utf8"

	"my-tools/internal/tool"
	"my-tools/tools/tts/audio"
	"my-tools/tools/tts/locales"
	ttsmili "my-tools/tools/tts/mili"
)

func validText(text string) error {
	if !utf8.ValidString(text) {
		return ErrEmpty
	}
	if isBlank(text) {
		return ErrEmpty
	}
	if utf8.RuneCountInString(text) > MaxInputRunes {
		return ErrTooLong
	}
	return nil
}

func isBlank(s string) bool {
	for _, r := range s {
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			return false
		}
	}
	return true
}

func (c *Controller) StartInstall() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return ErrClosed
	}
	if c.busyLocked() {
		c.mu.Unlock()
		return ErrBusy
	}
	if c.manager.Installed() {
		c.state.Installed = true
		c.mu.Unlock()
		return nil
	}
	c.cancelIdleLocked()
	job := c.job + 1
	c.job = job
	ctx, cancel := context.WithCancel(c.ctx)
	c.installCancel = cancel
	c.installing = true
	c.state.Installing = true
	c.state.Phase = PhaseInstalling
	c.state.Progress = Progress{Total: c.manager.TotalBytes()}
	c.state.ErrorKind = ""
	c.state.Error = ""
	c.notifyLocked()
	c.mu.Unlock()

	go func() {
		err := c.manager.Install(ctx, func(downloaded, total int64) {
			c.post(func() {
				c.mu.Lock()
				defer c.mu.Unlock()
				if c.closed || c.job != job || !c.installing {
					return
				}
				c.state.Progress = Progress{Downloaded: downloaded, Total: total}
				c.notifyLocked()
			})
		})
		c.post(func() {
			c.mu.Lock()
			if c.closed || c.job != job {
				c.mu.Unlock()
				return
			}
			c.installCancel = nil
			cancel()
			c.installing = false
			c.state.Installing = false
			c.state.Installed = c.manager.Installed()
			if err != nil && !errors.Is(err, context.Canceled) {
				c.state.Phase = PhaseFailed
				c.state.ErrorKind = "install"
				c.state.Error = err.Error()
			} else {
				c.state.Phase = PhaseIdle
			}
			c.notifyLocked()
			c.mu.Unlock()
		})
	}()
	return nil
}

func (c *Controller) CancelInstall() {
	c.mu.Lock()
	cancel := c.installCancel
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (c *Controller) Synthesize(text string) error {
	if err := validText(text); err != nil {
		return err
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return ErrClosed
	}
	if c.busyLocked() {
		c.mu.Unlock()
		return ErrBusy
	}
	if !c.manager.Installed() {
		c.state.Installed = false
		c.mu.Unlock()
		return ErrIncomplete
	}
	c.cancelIdleLocked()
	c.playSeq++
	c.playing = false
	if c.state.Phase == PhasePlaying {
		c.state.Phase = PhaseIdle
	}
	if c.player != nil {
		c.player.Stop()
	}
	job := c.job + 1
	c.job = job
	ctx, cancel := context.WithCancel(c.ctx)
	c.synthCancel = cancel
	c.synthesizing = true
	c.state.Phase = PhaseSynthesizing
	c.state.ErrorKind = ""
	c.state.Error = ""
	voice := c.applied.Voice
	speed := c.applied.Speed
	eng := c.engine
	c.notifyLocked()
	c.mu.Unlock()

	go func() {
		var err error
		if eng == nil {
			eng, err = c.newEngine()
			if err == nil {
				c.mu.Lock()
				if c.closed || c.job != job {
					c.mu.Unlock()
					_ = eng.Close()
					return
				}
				c.engine = eng
				c.mu.Unlock()
			}
		}
		var samples []float32
		var rate int
		if err == nil {
			samples, rate, err = eng.Synthesize(ctx, text, voice, speed)
		}
		var wav []byte
		if err == nil {
			wav, err = audio.EncodeWAV(samples, rate)
		}
		c.post(func() {
			c.mu.Lock()
			if c.closed || c.job != job {
				shouldClose := false
				if c.engine == eng {
					c.engine = nil
					shouldClose = true
				}
				if c.closed {
					c.synthesizing = false
				}
				c.mu.Unlock()
				if shouldClose && eng != nil {
					_ = eng.Close()
				}
				return
			}
			c.synthCancel = nil
			cancel()
			c.synthesizing = false
			if err != nil {
				c.state.Phase = PhaseFailed
				c.state.ErrorKind = synthErrorKind(err)
				c.state.Error = err.Error()
				c.scheduleIdleLocked()
				c.notifyLocked()
				c.mu.Unlock()
				return
			}
			c.playSeq++
			seq := c.playSeq
			c.playing = true
			c.state.Phase = PhasePlaying
			c.state.ErrorKind = ""
			c.state.Error = ""
			c.scheduleIdleLocked()
			c.notifyLocked()
			c.mu.Unlock()
			if c.player == nil {
				return
			}
			if err := c.player.Play(wav, func() {
				c.post(func() { c.finishedPlaying(seq) })
			}); err != nil {
				c.mu.Lock()
				if c.playSeq == seq && c.playing {
					c.playing = false
					c.state.Phase = PhaseFailed
					c.state.ErrorKind = "play"
					c.state.Error = err.Error()
					c.notifyLocked()
				}
				c.mu.Unlock()
			}
		})
	}()
	return nil
}

func synthErrorKind(err error) string {
	switch {
	case errors.Is(err, ttsmili.ErrAudioTooLong):
		return "long"
	case errors.Is(err, context.Canceled):
		return "canceled"
	default:
		return "synthesize"
	}
}

func (c *Controller) finishedPlaying(seq uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || seq != c.playSeq || !c.playing {
		return
	}
	c.playing = false
	if c.state.Phase == PhasePlaying {
		c.state.Phase = PhaseIdle
	}
	c.notifyLocked()
}

func (c *Controller) StopPlayback() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	changed := c.playing || c.state.Phase == PhasePlaying
	c.playSeq++
	c.playing = false
	if c.state.Phase == PhasePlaying {
		c.state.Phase = PhaseIdle
	}
	c.mu.Unlock()
	if c.player != nil {
		c.player.Stop()
	}
	if changed {
		c.mu.Lock()
		c.notifyLocked()
		c.mu.Unlock()
	}
}

func (c *Controller) Delete() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return ErrClosed
	}
	if c.busyLocked() {
		c.mu.Unlock()
		return ErrBusy
	}
	c.cancelIdleLocked()
	c.playSeq++
	c.playing = false
	if c.state.Phase == PhasePlaying {
		c.state.Phase = PhaseIdle
	}
	eng := c.engine
	c.engine = nil
	c.mu.Unlock()
	if c.player != nil {
		c.player.Stop()
	}
	if eng != nil {
		_ = eng.Close()
	}
	err := c.manager.Delete()
	c.mu.Lock()
	c.state.Installed = c.manager.Installed()
	if err != nil {
		c.state.Phase = PhaseFailed
		c.state.ErrorKind = "delete"
		c.state.Error = err.Error()
	} else {
		c.state.Phase = PhaseIdle
		c.state.ErrorKind = ""
		c.state.Error = ""
	}
	c.notifyLocked()
	c.mu.Unlock()
	return err
}

func (c *Controller) Dirty() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.installing || c.synthesizing
}

func (c *Controller) LeaveConfirm() tool.ConfirmRequest {
	c.mu.Lock()
	installing := c.installing
	c.mu.Unlock()
	if installing {
		return tool.ConfirmRequest{
			Title:        locales.TtsLeaveInstallTitle(),
			Message:      locales.TtsLeaveInstallMessage(),
			ConfirmLabel: locales.TtsLeaveStay(),
			Danger:       true,
		}
	}
	return tool.ConfirmRequest{
		Title:        locales.TtsLeaveSynthTitle(),
		Message:      locales.TtsLeaveSynthMessage(),
		ConfirmLabel: locales.TtsLeaveStay(),
		Danger:       true,
	}
}
