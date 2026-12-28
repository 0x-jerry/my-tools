package tool

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sync"
)

var (
	idPattern   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)
	ErrDisabled = errors.New("tool: disabled")
)

type entry struct {
	def     Definition
	mu      sync.Mutex
	enabled bool
	ctl     Controller
}

// Registry holds tool definitions and the controllers loaded from them.
type Registry struct {
	order   []string
	entries map[string]*entry
}

// NewRegistry validates definitions and preserves their order.
func NewRegistry(defs ...Definition) (*Registry, error) {
	r := &Registry{entries: make(map[string]*entry, len(defs))}
	for _, def := range defs {
		if !idPattern.MatchString(def.ID) {
			return nil, fmt.Errorf("tool: invalid ID %q", def.ID)
		}
		if def.Name == nil || def.Name() == "" {
			return nil, fmt.Errorf("tool %q: name is required", def.ID)
		}
		if def.Summary == nil || def.Summary() == "" {
			return nil, fmt.Errorf("tool %q: summary is required", def.ID)
		}
		if def.Open == nil {
			return nil, fmt.Errorf("tool %q: Open is required", def.ID)
		}
		if _, ok := r.entries[def.ID]; ok {
			return nil, fmt.Errorf("tool: duplicate ID %q", def.ID)
		}
		r.order = append(r.order, def.ID)
		r.entries[def.ID] = &entry{def: def, enabled: true}
	}
	return r, nil
}

// List returns all metadata in registration order as a copy.
func (r *Registry) List() []Definition {
	if r == nil {
		return nil
	}
	out := make([]Definition, 0, len(r.order))
	for _, id := range r.order {
		out = append(out, r.entries[id].def)
	}
	return out
}

// Enabled returns metadata for tools enabled for this session.
func (r *Registry) Enabled() []Definition {
	if r == nil {
		return nil
	}
	out := make([]Definition, 0, len(r.order))
	for _, id := range r.order {
		e := r.entries[id]
		e.mu.Lock()
		enabled := e.enabled
		e.mu.Unlock()
		if enabled {
			out = append(out, e.def)
		}
	}
	return out
}

// Lookup finds a definition without loading it.
func (r *Registry) Lookup(id string) (Definition, bool) {
	if r == nil {
		return Definition{}, false
	}
	e, ok := r.entries[id]
	if !ok {
		return Definition{}, false
	}
	return e.def, true
}

// IsEnabled reports whether a tool is enabled for this session.
func (r *Registry) IsEnabled(id string) bool {
	if r == nil {
		return false
	}
	e, ok := r.entries[id]
	if !ok {
		return false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.enabled
}

// SetEnabled changes whether a tool can be loaded. Disabling unloads it.
func (r *Registry) SetEnabled(id string, enabled bool) error {
	if r == nil {
		return fmt.Errorf("tool: unknown tool %q", id)
	}
	e, ok := r.entries[id]
	if !ok {
		return fmt.Errorf("tool: unknown tool %q", id)
	}
	e.mu.Lock()
	e.enabled = enabled
	var ctl Controller
	if !enabled {
		ctl = e.ctl
		e.ctl = nil
	}
	e.mu.Unlock()
	if ctl == nil {
		return nil
	}
	if closer, ok := ctl.(Closer); ok {
		if err := closer.Close(); err != nil {
			return fmt.Errorf("tool %s: %w", id, err)
		}
	}
	return nil
}

// Load opens a tool once and caches a successful controller. Failures are
// not cached. Concurrent loads of the same tool run the factory once.
func (r *Registry) Load(ctx context.Context, id string, env Env) (Controller, error) {
	if r == nil {
		return nil, fmt.Errorf("tool: unknown tool %q", id)
	}
	e, ok := r.entries[id]
	if !ok {
		return nil, fmt.Errorf("tool: unknown tool %q", id)
	}
	if env.Ctx == nil {
		env.Ctx = ctx
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.enabled {
		return nil, ErrDisabled
	}
	if e.ctl != nil {
		return e.ctl, nil
	}
	if e.def.Open == nil {
		return nil, errors.New("tool: Open is required")
	}
	ctl, err := e.def.Open(env)
	if err != nil {
		return nil, err
	}
	if ctl == nil {
		return nil, fmt.Errorf("tool %q: Open returned nil controller", id)
	}
	e.ctl = ctl
	return ctl, nil
}

// Loaded returns an already loaded controller without opening the tool.
func (r *Registry) Loaded(id string) (Controller, bool) {
	if r == nil {
		return nil, false
	}
	e, ok := r.entries[id]
	if !ok {
		return nil, false
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.ctl, e.ctl != nil
}

// Unload closes and clears one tool's controller.
func (r *Registry) Unload(id string) error {
	if r == nil {
		return nil
	}
	e, ok := r.entries[id]
	if !ok {
		return nil
	}
	e.mu.Lock()
	ctl := e.ctl
	e.ctl = nil
	e.mu.Unlock()
	if closer, ok := ctl.(Closer); ok {
		if err := closer.Close(); err != nil {
			return fmt.Errorf("tool %s: %w", id, err)
		}
	}
	return nil
}

// DispatchLink gives the first matching enabled tool a chance to handle raw.
func (r *Registry) DispatchLink(raw string, host Host) bool {
	if r == nil {
		return false
	}
	defs := r.Enabled()
	for _, def := range defs {
		for _, link := range def.Links {
			if link.Match == nil || !link.Match(raw) {
				continue
			}
			if link.Handle != nil {
				link.Handle(raw, host)
			}
			return true
		}
	}
	return false
}

// Close unloads all loaded controllers.
func (r *Registry) Close() error {
	if r == nil {
		return nil
	}
	var errs []error
	for _, id := range r.order {
		if err := r.Unload(id); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// NativeLink asks a tool to validate a native message and build its deep link.
func (r *Registry) NativeLink(toolID string, data json.RawMessage) (string, error) {
	if r == nil {
		return "", fmt.Errorf("unsupported tool %q", toolID)
	}
	e, ok := r.entries[toolID]
	if !ok || e.def.NativeLink == nil {
		return "", fmt.Errorf("unsupported tool %q", toolID)
	}
	return e.def.NativeLink(data)
}
