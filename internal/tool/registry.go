package tool

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"sync"
)

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

type entry struct {
	def Definition
	mu  sync.Mutex
	ctl Controller
}

// Registry holds tool definitions and the controllers opened from them.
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
		r.entries[def.ID] = &entry{def: def}
	}
	return r, nil
}

// List returns metadata in registration order as a copy.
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

// Lookup finds a definition without opening it.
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

// Open opens a tool once and caches a successful controller. Failures are
// not cached. Concurrent opens of the same tool run the factory once.
func (r *Registry) Open(ctx context.Context, id string, env Env) (Controller, error) {
	e, ok := r.entries[id]
	if !ok {
		return nil, fmt.Errorf("tool: unknown tool %q", id)
	}
	if env.Ctx == nil {
		env.Ctx = ctx
	}
	e.mu.Lock()
	defer e.mu.Unlock()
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

// Close releases controllers that implement interface{ Close() error }.
func (r *Registry) Close() error {
	if r == nil {
		return nil
	}
	var errs []error
	for _, id := range r.order {
		e := r.entries[id]
		e.mu.Lock()
		ctl := e.ctl
		e.ctl = nil
		e.mu.Unlock()
		if closer, ok := ctl.(interface{ Close() error }); ok {
			if err := closer.Close(); err != nil {
				errs = append(errs, fmt.Errorf("tool %s: %w", id, err))
			}
		}
	}
	return errors.Join(errs...)
}
