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
		return fmt.Errorf("asr: nil adapter factory")
	}
	spec := factory.Spec()
	if spec.ID == "" {
		return fmt.Errorf("asr: adapter id is empty")
	}
	if _, ok := r.Get(spec.ID); ok {
		return fmt.Errorf("asr: duplicate adapter %q", spec.ID)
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

func (r *Registry) DefaultSpec() Spec {
	factory, ok := r.Default()
	if !ok {
		return Spec{}
	}
	return factory.Spec()
}

func (r *Registry) OpenDefault(dataDir string) (Adapter, error) {
	factory, ok := r.Default()
	if !ok {
		return nil, fmt.Errorf("asr: no adapter registered")
	}
	return factory.Open(dataDir)
}
