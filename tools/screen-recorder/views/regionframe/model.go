package regionframe

import (
	"time"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"

	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/region"
)

type viewState struct {
	Layout      region.Layout
	Phase       controller.Phase
	Settings    controller.Settings
	Output      string
	ErrorKind   controller.ErrorKind
	ErrorDetail string
	StartedAt   time.Time
}

type dragState struct {
	active bool
	handle region.Handle
	x, y   int
}

type model struct {
	ctrl        *controller.Controller
	state       *ui.Signal[*viewState]
	elapsed     *ui.Signal[string]
	actionErr   *ui.Signal[string]
	cursor      func() (int, int)
	onClose     func()
	beforeStart func()
	drag        dragState
}

func newModel(ctrl *controller.Controller, cursor func() (int, int), onClose func()) *model {
	return &model{
		ctrl:      ctrl,
		state:     ui.NewSignal(&viewState{}),
		elapsed:   ui.NewSignal("00:00"),
		actionErr: ui.NewSignal(""),
		cursor:    cursor,
		onClose:   onClose,
	}
}

func (m *model) setActionErr(text string) {
	components.SetSignal(m.actionErr, text)
}
