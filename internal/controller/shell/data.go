package shell

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"

	"my-tools/internal/components"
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

func (s *Shell) dataMessages() locales.Messages {
	tag := components.SelectedLanguage()
	if tag == "" {
		tag = i18n.Locale()
	}
	return locales.In(tag)
}

func (s *Shell) exportData() (string, error) {
	if s.data == nil {
		return "", errors.New(s.dataMessages().SettingsDataUnavailable())
	}
	pick := s.pickExport
	if pick == nil {
		pick = s.pickExportPath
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

func (s *Shell) importData() (func(), error) {
	if s.data == nil {
		return nil, errors.New(s.dataMessages().SettingsDataUnavailable())
	}
	pick := s.pickImport
	if pick == nil {
		pick = s.pickImportPath
	}
	src, err := pick()
	if err != nil || src == "" {
		return nil, err
	}
	if err := s.data.PrepareImport(src); err != nil {
		return nil, err
	}
	return func() {
		m := s.dataMessages()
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

func (s *Shell) pickExportPath() (string, error) {
	m := s.dataMessages()
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      s.window,
		Title:       m.SettingsDataExportDialogTitle(),
		DefaultPath: "my-tools-backup-" + time.Now().Format("20060102-150405") + ".zip",
		Filters:     []mygo.FileFilter{{Name: "ZIP", Extensions: []string{"zip"}}},
	})
	return path, err
}

func (s *Shell) pickImportPath() (string, error) {
	m := s.dataMessages()
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:  s.window,
		Title:   m.SettingsDataImportDialogTitle(),
		Filters: []mygo.FileFilter{{Name: "ZIP", Extensions: []string{"zip"}}},
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}
