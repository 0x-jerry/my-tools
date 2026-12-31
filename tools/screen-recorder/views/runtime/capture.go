//go:build windows

package runtime

import (
	"context"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/screencapture"
	"golang.org/x/sys/windows"

	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/region"
)

type Capture interface {
	Start(ctx context.Context, src controller.Source, settings controller.Settings) (Stream, error)
	List(ctx context.Context) ([]region.Display, []controller.Window)
}

type recordingStream struct {
	rec    *screencapture.Recording
	frames chan Frame
}

func (s *recordingStream) Frames() <-chan Frame { return s.frames }
func (s *recordingStream) Stop() error          { return s.rec.Stop() }
func (s *recordingStream) Err() error           { return s.rec.Err() }

type desktopCapture struct{}

func (desktopCapture) Start(ctx context.Context, src controller.Source, settings controller.Settings) (Stream, error) {
	var source screencapture.Source
	switch src.Kind {
	case controller.SourceWindow:
		source = screencapture.WindowSource(src.WindowID)
	case controller.SourceDisplay, controller.SourceRegion:
		source = screencapture.DisplaySource(src.DisplayID)
	default:
		return nil, ErrSource
	}
	rec, err := screencapture.Record(context.Background(), source, screencapture.Options{
		FrameRate:  settings.FrameRate,
		HideCursor: !settings.ShowCursor,
	})
	if err != nil {
		return nil, err
	}
	s := &recordingStream{rec: rec, frames: make(chan Frame, 2)}
	go func() {
		defer close(s.frames)
		for f := range rec.Frames() {
			s.frames <- Frame{Image: f.Image, Time: int64(f.Time)}
		}
	}()
	return s, nil
}

func (desktopCapture) List(context.Context) ([]region.Display, []controller.Window) {
	var displays []region.Display
	for _, d := range mygo.Screen.Displays() {
		displays = append(displays, region.Display{
			ID:     d.ID,
			Bounds: region.Rect{X: d.Bounds.X, Y: d.Bounds.Y, Width: d.Bounds.Width, Height: d.Bounds.Height},
			Work:   region.Rect{X: d.WorkArea.X, Y: d.WorkArea.Y, Width: d.WorkArea.Width, Height: d.WorkArea.Height},
			Scale:  d.ScaleFactor,
		})
	}
	wins, err := screencapture.Windows(context.Background())
	if err != nil {
		return displays, nil
	}
	windowsList := make([]controller.Window, 0, len(wins))
	for _, w := range wins {
		windowsList = append(windowsList, controller.Window{
			ID:     w.ID,
			Title:  w.Title,
			App:    w.App,
			Bounds: region.Rect{X: w.Bounds.X, Y: w.Bounds.Y, Width: w.Bounds.Width, Height: w.Bounds.Height},
		})
	}
	return displays, windowsList
}

func defaultOutputDir() (string, error) {
	path, err := windows.KnownFolderPath(windows.FOLDERID_Videos, 0)
	if err != nil {
		return "", err
	}
	return path + `\My Tools`, nil
}
