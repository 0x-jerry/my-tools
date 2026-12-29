package shell

import (
	"context"
	"errors"
	"time"

	"github.com/egoist/mygo"

	"my-tools/internal/controller/update"
)

// NewUpdateController creates the app's update controller backed by MyGo.
func NewUpdateController(interval time.Duration) *update.Controller {
	return update.New(mygoUpdateBackend{}, mygo.RunOnMain, interval)
}

type mygoUpdateBackend struct{}

func (mygoUpdateBackend) Check(ctx context.Context) (update.Release, error) {
	up, err := mygo.Updater.Check(ctx)
	if err != nil {
		if errors.Is(err, mygo.ErrUpdatesDisabled) {
			return nil, update.ErrUnavailable
		}
		return nil, err
	}
	if up == nil {
		return nil, nil
	}
	return mygoRelease{up: up}, nil
}

func (mygoUpdateBackend) Relaunch() {
	mygo.App.Relaunch()
}

type mygoRelease struct {
	up *mygo.Update
}

func (r mygoRelease) Version() string {
	return r.up.Version
}

func (r mygoRelease) Install(ctx context.Context, progress func(downloaded, total int64)) error {
	return r.up.Install(ctx, progress)
}
