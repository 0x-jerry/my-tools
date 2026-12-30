package runtime

import (
	"context"
	"errors"
	"testing"

	"my-tools/tools/asr/adapter"
	"my-tools/tools/asr/controller"
)

type multiModelBackend struct {
	supportsLID bool
}

func (b multiModelBackend) Spec() adapter.Spec {
	return adapter.Spec{
		ID:                 "fake",
		Languages:          []adapter.Language{{Code: "zh"}, {Code: "en"}},
		Assets:             []adapter.Asset{{ID: "model:zh", Kind: adapter.AssetModel, Language: "zh"}, {ID: "model:en", Kind: adapter.AssetModel, Language: "en"}},
		SupportsLanguageID: b.supportsLID,
	}
}
func (multiModelBackend) UI() adapter.UI                { return nil }
func (multiModelBackend) AssetInstalled(id string) bool { return true }
func (multiModelBackend) InstallAsset(context.Context, string, func(adapter.Progress)) error {
	return nil
}
func (multiModelBackend) DeleteAsset(string) error  { return nil }
func (multiModelBackend) NewEngine() adapter.Engine { return &fakeEngine{} }

func TestAutoWithMultipleModelsRequiresLanguageID(t *testing.T) {
	ctrl := controller.New(context.Background(), nil, multiModelBackend{supportsLID: false})
	defer ctrl.Close()
	r := &Runtime{ctrl: ctrl, engine: &fakeEngine{}}
	if _, _, err := r.recordingPlan(); !errors.Is(err, adapter.ErrLanguageIDUnsupported) {
		t.Fatalf("recording plan error = %v", err)
	}
}
