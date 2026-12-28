package dictionary

import (
	"context"
	"errors"
	"fmt"
	"regexp"
)

var adapterIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Registry keeps adapters in registration order.
type Registry struct {
	ordered []Adapter
	byID    map[string]Adapter
}

// NewRegistry validates adapters and returns a registry.
func NewRegistry(adapters ...Adapter) (*Registry, error) {
	r := &Registry{byID: make(map[string]Adapter, len(adapters))}
	for _, adapter := range adapters {
		if adapter == nil {
			return nil, errors.New("dictionary: nil adapter")
		}
		id := adapter.ID()
		if !adapterIDPattern.MatchString(id) {
			return nil, fmt.Errorf("dictionary: invalid adapter ID %q", id)
		}
		if adapter.Name() == "" {
			return nil, fmt.Errorf("dictionary: adapter %q has no name", id)
		}
		if _, ok := r.byID[id]; ok {
			return nil, fmt.Errorf("dictionary: duplicate adapter ID %q", id)
		}
		r.ordered = append(r.ordered, adapter)
		r.byID[id] = adapter
	}
	return r, nil
}

// All returns adapters in registration order as a copy.
func (r *Registry) All() []Adapter {
	if r == nil {
		return nil
	}
	return append([]Adapter(nil), r.ordered...)
}

// Lookup finds an adapter by ID.
func (r *Registry) Lookup(id string) (Adapter, bool) {
	if r == nil {
		return nil, false
	}
	a, ok := r.byID[id]
	return a, ok
}

// DefaultFor picks the first adapter that supports the language pair, falling
// back to one with the same source language, then the first registered.
func (r *Registry) DefaultFor(fromLang, toLang string) Adapter {
	if r == nil || len(r.ordered) == 0 {
		return nil
	}
	for _, a := range r.ordered {
		if a.Supports(fromLang, toLang) {
			return a
		}
	}
	for _, a := range r.ordered {
		if fromLang != "" && a.Supports(fromLang, a.TargetLanguage()) {
			return a
		}
	}
	return r.ordered[0]
}

// Lookup runs the named adapter. It is a small convenience for callers that
// only have a registry.
func (r *Registry) LookupTerm(ctx context.Context, id, term string) (Result, error) {
	a, ok := r.Lookup(id)
	if !ok {
		return Result{}, fmt.Errorf("dictionary: adapter %q not found", id)
	}
	return a.Lookup(ctx, term)
}
