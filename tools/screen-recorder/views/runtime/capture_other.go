//go:build !windows

package runtime

import (
	"context"
	"errors"

	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/region"
)

type Capture interface {
	Start(ctx context.Context, src controller.Source, settings controller.Settings) (Stream, error)
	List(ctx context.Context) ([]region.Display, []controller.Window)
}

type desktopCapture struct{}

func (desktopCapture) Start(context.Context, controller.Source, controller.Settings) (Stream, error) {
	return nil, errors.ErrUnsupported
}

func (desktopCapture) List(context.Context) ([]region.Display, []controller.Window) {
	return nil, nil
}

func defaultOutputDir() (string, error) { return "", errors.ErrUnsupported }
