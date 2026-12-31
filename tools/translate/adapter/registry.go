package adapter

import "fmt"

type Registry struct {
	factories []Factory
}

func NewRegistry(factories ...Factory) (*Registry, error) {
	r := &Registry{}
	for _, factory := range factories {
		if err := r.Register(factory); err != nil {
			return nil, err
		}
	}
	return r, nil
}

func (r *Registry) Register(factory Factory) error {
	if factory == nil {
		return fmt.Errorf("translate: nil adapter factory")
	}
	id := factory.Spec().ID
	if id == "" {
		return fmt.Errorf("translate: adapter id is empty")
	}
	if _, ok := r.Get(id); ok {
		return fmt.Errorf("translate: duplicate adapter %q", id)
	}
	r.factories = append(r.factories, factory)
	return nil
}

func (r *Registry) Get(id string) (Factory, bool) {
	for _, factory := range r.factories {
		if factory.Spec().ID == id {
			return factory, true
		}
	}
	return nil, false
}

func (r *Registry) Default() (Factory, bool) {
	if len(r.factories) == 0 {
		return nil, false
	}
	return r.factories[0], true
}

func (r *Registry) Specs() []Spec {
	out := make([]Spec, 0, len(r.factories))
	for _, factory := range r.factories {
		out = append(out, factory.Spec())
	}
	return out
}

func (r *Registry) Supports(id, from, to string) bool {
	factory, ok := r.Get(id)
	return ok && factory.Supports(from, to)
}
