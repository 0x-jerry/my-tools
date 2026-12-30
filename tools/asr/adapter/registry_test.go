package adapter

import (
	"context"
	"testing"
)

type fakeFactory struct{ spec Spec }

func (f fakeFactory) Spec() Spec                   { return f.spec }
func (f fakeFactory) Open(string) (Adapter, error) { return fakeAdapter{spec: f.spec}, nil }

type fakeAdapter struct{ spec Spec }

func (a fakeAdapter) Spec() Spec                                                 { return a.spec }
func (a fakeAdapter) UI() UI                                                     { return nil }
func (a fakeAdapter) AssetInstalled(string) bool                                 { return false }
func (a fakeAdapter) InstallAsset(context.Context, string, func(Progress)) error { return nil }
func (a fakeAdapter) DeleteAsset(string) error                                   { return nil }
func (a fakeAdapter) NewEngine() Engine                                          { return nil }

func TestRegistryKeepsRegistrationOrderAndRejectsDuplicates(t *testing.T) {
	first := Spec{ID: "first", Languages: []Language{{Code: "zh", DetectCode: "zh-Hans"}}}
	second := Spec{ID: "second"}
	reg, err := NewRegistry(fakeFactory{spec: first}, fakeFactory{spec: second})
	if err != nil {
		t.Fatal(err)
	}
	if got := reg.DefaultSpec().ID; got != "first" {
		t.Fatalf("default = %q", got)
	}
	if len(reg.Specs()) != 2 || reg.Specs()[1].ID != "second" {
		t.Fatalf("specs = %+v", reg.Specs())
	}
	if err := reg.Register(fakeFactory{spec: first}); err == nil {
		t.Fatal("duplicate adapter accepted")
	}
	if err := reg.Register(fakeFactory{spec: Spec{}}); err == nil {
		t.Fatal("empty adapter id accepted")
	}
	opened, err := reg.OpenDefault(t.TempDir())
	if err != nil || opened.Spec().ID != "first" {
		t.Fatalf("open default = %+v, %v", opened, err)
	}
}
