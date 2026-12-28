package shell

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"my-tools/internal/tool"
	"my-tools/locales"
)

// DataService exports and stages imports of application data archives.
type DataService interface {
	Export(ctx context.Context, dest string) error
	PrepareImport(src string) error
	DiscardImport()
}

// SetDataService attaches the backup service used by the data settings card.
func (s *Shell) SetDataService(service DataService) {
	s.data = service
}

func (s *Shell) exportData(locale string) (string, error) {
	if s.data == nil {
		return "", errors.New(locales.In(locale).SettingsDataUnavailable())
	}
	pick := s.pickExport
	if pick == nil {
		pick = func() (string, error) { return s.pickExportPath(locale) }
	}
	dest, err := pick()
	if err != nil || dest == "" {
		return "", err
	}
	if !strings.EqualFold(filepath.Ext(dest), ".zip") {
		dest += ".zip"
	}
	if err := s.data.Export(s.env.Ctx, dest); err != nil {
		return "", err
	}
	return dest, nil
}

func (s *Shell) importData(locale string) (func(), error) {
	if s.data == nil {
		return nil, errors.New(locales.In(locale).SettingsDataUnavailable())
	}
	pick := s.pickImport
	if pick == nil {
		pick = func() (string, error) { return s.pickImportPath(locale) }
	}
	src, err := pick()
	if err != nil || src == "" {
		return nil, err
	}
	if err := s.data.PrepareImport(src); err != nil {
		return nil, err
	}
	return func() {
		m := locales.In(locale)
		ok := s.showConfirmAction(tool.ConfirmRequest{
			Title:        m.SettingsDataImportConfirmTitle(),
			Message:      m.SettingsDataImportConfirmMessage(),
			ConfirmLabel: m.SettingsDataImportConfirmAction(),
			Danger:       true,
		}, func() {
			if s.relaunch != nil {
				s.relaunch()
			}
		}, func() {
			s.data.DiscardImport()
		})
		if !ok {
			s.data.DiscardImport()
		}
	}, nil
}

func (s *Shell) pickExportPath(locale string) (string, error) {
	m := locales.In(locale)
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      s.dialogParent(),
		Title:       m.SettingsDataExportDialogTitle(),
		DefaultPath: "my-tools-backup-" + time.Now().Format("20060102-150405") + ".zip",
		Filters:     []mygo.FileFilter{{Name: "ZIP", Extensions: []string{"zip"}}},
	})
	return path, err
}

func (s *Shell) pickImportPath(locale string) (string, error) {
	m := locales.In(locale)
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:  s.dialogParent(),
		Title:   m.SettingsDataImportDialogTitle(),
		Filters: []mygo.FileFilter{{Name: "ZIP", Extensions: []string{"zip"}}},
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}
