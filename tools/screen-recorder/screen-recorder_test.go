package screenrecorder

import (
	"context"
	"testing"

	"my-tools/internal/tool"
	"my-tools/tools/screen-recorder/controller"
)

func TestToolDefinition(t *testing.T) {
	def := Tool()
	if def.ID != controller.ToolID || def.Icon != "video" {
		t.Fatalf("id=%q icon=%q", def.ID, def.Icon)
	}
	if def.Name() == "" || def.Summary() == "" || len(def.Tags()) == 0 {
		t.Fatal("missing metadata")
	}
	if def.Settings == nil {
		t.Fatal("missing settings model")
	}
	if def.SettingView != nil || def.TrayView != nil || def.DeepLink != nil || def.ToolbarActions != nil || def.NativeLink != nil {
		t.Fatal("unexpected extra surface")
	}
	if _, err := def.Open(tool.Env{}); err == nil {
		t.Fatal("open without settings succeeded")
	}
	if _, err := def.Activate(nil, nil); err == nil {
		t.Fatal("activate with invalid controller succeeded")
	}
	ctrl, err := controller.New(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ctrl.Close()
	if view, ok := def.ContentView(ctrl, nil); !ok || view == nil {
		t.Fatal("content view missing")
	}
}
