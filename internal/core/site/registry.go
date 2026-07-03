package site

import "fmt"

type Registry struct {
	adapters map[string]Adapter
}

func NewRegistry(adapters ...Adapter) Registry {
	reg := Registry{adapters: map[string]Adapter{}}
	for _, adapter := range adapters {
		reg.adapters[adapter.Manifest().ID] = adapter
	}
	return reg
}

func (r Registry) Get(id string) (Adapter, error) {
	adapter, ok := r.adapters[id]
	if !ok {
		return nil, fmt.Errorf("unknown site %q", id)
	}
	return adapter, nil
}

func (r Registry) Manifests() []Manifest {
	out := make([]Manifest, 0, len(r.adapters))
	for _, adapter := range r.adapters {
		out = append(out, adapter.Manifest())
	}
	return out
}
