package controller

import (
	"encoding/json"
	"time"
)

func (c *Controller) Starting(gen uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return !c.closed && gen == c.gen && c.state.Phase == PhaseStarting
}

func (c *Controller) MarkRecording(gen uint64, output string) bool {
	c.mu.Lock()
	if c.closed || gen != c.gen || c.state.Phase != PhaseStarting {
		c.mu.Unlock()
		return false
	}
	c.state.Phase = PhaseRecording
	c.state.Output = output
	c.state.StartedAt = time.Now()
	c.mu.Unlock()
	c.notify()
	return true
}

func (c *Controller) Finish(gen uint64, output string, kind ErrorKind, detail string) {
	c.mu.Lock()
	if c.closed || gen != c.gen {
		c.mu.Unlock()
		return
	}
	if output != "" {
		c.state.Output = output
	}
	if kind == ErrorNoFrames {
		c.state.Phase = PhaseIdle
		c.state.ErrorKind = kind
		c.state.ErrorDetail = detail
	} else if kind != ErrorNone {
		c.state.Phase = PhaseFailed
		c.state.ErrorKind = kind
		c.state.ErrorDetail = detail
	} else {
		c.state.Phase = PhaseIdle
		c.state.ErrorKind = ErrorNone
		c.state.ErrorDetail = ""
	}
	c.state.ActiveSource = Source{}
	c.mu.Unlock()
	c.notify()
}

func (c *Controller) Gen() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gen
}

func mustJSON(v any) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage("{}")
	}
	return data
}
