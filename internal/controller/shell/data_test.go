package shell

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	appsettings "my-tools/internal/controller/settings"
	"my-tools/internal/tool"
)

type fakeDataService struct {
	exportDest string
	exportErr  error
	prepareSrc string
	prepareErr error
	discarded  bool
}

func (f *fakeDataService) Export(_ context.Context, dest string) error {
	f.exportDest = dest
	return f.exportErr
}

func (f *fakeDataService) PrepareImport(src string) error {
	f.prepareSrc = src
	return f.prepareErr
}

func (f *fakeDataService) DiscardImport() { f.discarded = true }

func newDataTestShell(t *testing.T) *Shell {
	t.Helper()
	ctrl := appsettings.NewController(appsettings.NewStore(t.TempDir()), appsettings.DefaultPreferences())
	reg, err := tool.NewRegistry()
	if err != nil {
		t.Fatal(err)
	}
	return New(reg, tool.Env{Ctx: context.Background()}, ctrl, nil)
}

func TestExportDataAddsZipExtension(t *testing.T) {
	s := newDataTestShell(t)
	service := &fakeDataService{}
	s.SetDataService(service)
	dest := filepath.Join(t.TempDir(), "backup")
	s.actions.pickExport = func() (string, error) { return dest, nil }
	got, err := s.exportData("zh-Hans")
	if err != nil {
		t.Fatal(err)
	}
	want := dest + ".zip"
	if got != want || service.exportDest != want {
		t.Fatalf("export = %q, service dest = %q, want %q", got, service.exportDest, want)
	}
}

func TestImportDataPreparesAndConfirmsReload(t *testing.T) {
	s := newDataTestShell(t)
	service := &fakeDataService{}
	s.SetDataService(service)
	s.actions.pickImport = func() (string, error) { return "backup.zip", nil }
	relaunched := false
	s.actions.relaunch = func() { relaunched = true }
	confirm, err := s.importData("zh-Hans")
	if err != nil {
		t.Fatal(err)
	}
	if confirm == nil {
		t.Fatal("missing import confirmation")
	}
	confirm()
	if service.prepareSrc != "backup.zip" {
		t.Fatalf("prepare src = %q", service.prepareSrc)
	}
	if !s.confirm.open.Peek() || s.confirm.req.Title == "" || !s.confirm.req.Danger {
		t.Fatalf("confirm not shown: open=%v req=%+v", s.confirm.open.Peek(), s.confirm.req)
	}
	s.confirmed()
	if !relaunched {
		t.Fatal("import did not relaunch")
	}
	if service.discarded {
		t.Fatal("accepted import was discarded")
	}
}

func TestImportDataCancelsAndDiscardsStage(t *testing.T) {
	s := newDataTestShell(t)
	service := &fakeDataService{}
	s.SetDataService(service)
	s.actions.pickImport = func() (string, error) { return "backup.zip", nil }
	confirm, err := s.importData("zh-Hans")
	if err != nil {
		t.Fatal(err)
	}
	confirm()
	s.confirm.open.Set(false)
	s.confirmClosed()
	if !service.discarded {
		t.Fatal("cancelled import was not discarded")
	}
}

func TestImportDataSurfacesPrepareError(t *testing.T) {
	s := newDataTestShell(t)
	service := &fakeDataService{prepareErr: errors.New("bad archive")}
	s.SetDataService(service)
	s.actions.pickImport = func() (string, error) { return "backup.zip", nil }
	confirm, err := s.importData("zh-Hans")
	if err == nil || err.Error() != "bad archive" || confirm != nil {
		t.Fatalf("importData = %v, %v", confirm != nil, err)
	}
	if s.confirm.open.Peek() {
		t.Fatal("confirm shown after prepare error")
	}
}

func TestSettingsDataCardUsesShellActions(t *testing.T) {
	s := newDataTestShell(t)
	service := &fakeDataService{}
	s.SetDataService(service)
	exportPath := filepath.Join(t.TempDir(), "backup.zip")
	s.actions.pickExport = func() (string, error) { return exportPath, nil }
	s.actions.pickImport = func() (string, error) { return "backup.zip", nil }
	relaunched := false
	s.actions.relaunch = func() { relaunched = true }
	s.core.router.Transition = ui.PageNone
	tt := ui.NewTester(s.View(), 1200, 1400)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "data card", func() bool {
		return tt.HasText("数据") && tt.HasText("导入") && tt.HasText("导出")
	})
	if err := tt.Click("导出"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "export done", func() bool {
		return service.exportDest == exportPath && tt.HasText("已导出到 "+exportPath)
	})
	if err := tt.Click("导入"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "import confirm", func() bool {
		return service.prepareSrc == "backup.zip" && s.confirm.open.Peek()
	})
	if err := tt.Click("导入并重启"); err != nil {
		t.Fatal(err)
	}
	waitUI(t, tt, "import relaunch", func() bool { return relaunched })
}
