package adapter

import "testing"

type fakeFactory struct {
	id string
}

func (f fakeFactory) Spec() Spec                   { return Spec{ID: f.id, Name: f.id} }
func (f fakeFactory) Supports(a, b string) bool    { return a == "a" && b == "b" }
func (f fakeFactory) Open(string) (Adapter, error) { return nil, nil }

func TestRegistry(t *testing.T) {
	if _, err := NewRegistry(fakeFactory{"one"}, fakeFactory{"one"}); err == nil {
		t.Fatal("duplicate accepted")
	}
	if _, err := NewRegistry(fakeFactory{""}); err == nil {
		t.Fatal("empty id accepted")
	}
	r, _ := NewRegistry(fakeFactory{"one"}, fakeFactory{"two"})
	if f, ok := r.Default(); !ok || f.Spec().ID != "one" {
		t.Fatal("default is not first")
	}
	if !r.Supports("one", "a", "b") || r.Supports("none", "a", "b") {
		t.Fatal("supports mismatch")
	}
}
