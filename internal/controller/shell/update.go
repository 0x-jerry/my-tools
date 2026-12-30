package shell

import (
	"context"
	"errors"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"

	"my-tools/internal/controller/update"
)

// NewUpdateController creates the app's update controller backed by MyGo.
func NewUpdateController(interval time.Duration) *update.Controller {
	var backend update.Backend = mygoUpdateBackend{}
	if mygo.IsDev() {
		backend = &fakeUpdateBackend{}
	}
	return update.New(backend, mygo.RunOnMain, interval)
}

type fakeUpdateBackend struct {
	checks atomic.Int32
}

func (b *fakeUpdateBackend) Check(ctx context.Context) (update.Release, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(500 * time.Millisecond):
	}
	if b.checks.Add(1) == 1 {
		return nil, errors.New("mock update check error")
	}
	return fakeUpdateRelease{}, nil
}

func (*fakeUpdateBackend) Relaunch() {
	mygo.App.Relaunch()
}

type fakeUpdateRelease struct{}

func (fakeUpdateRelease) Version() string { return "9.9.9" }

func (fakeUpdateRelease) Install(ctx context.Context, progress func(int64, int64)) error {
	const total = int64(20 << 20)
	for done := int64(0); done <= total; done += 1 << 20 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		progress(done, total)
		time.Sleep(100 * time.Millisecond)
	}
	return nil
}

func (s *Shell) showUpdateError() {
	s.showMain()
	s.core.router.Push("/about")
	if s.core.update != nil {
		s.core.update.ShowErrorDetails()
	}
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
