package content

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tool"
	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/locales"
)

type pageClock struct {
	now   func() time.Time
	after func(time.Duration, func()) func()
}

func defaultPageClock() pageClock {
	return pageClock{
		now: time.Now,
		after: func(d time.Duration, fn func()) func() {
			timer := time.AfterFunc(d, fn)
			return func() { timer.Stop() }
		},
	}
}

func Page(ctrl *controller.Controller, host tool.Host) func() {
	return pageWith(ctrl, host, defaultPageClock(), mygo.Shell.OpenPath)
}

func pageWithClock(ctrl *controller.Controller, host tool.Host, clk pageClock) func() {
	return pageWith(ctrl, host, clk, mygo.Shell.OpenPath)
}

func pageWith(ctrl *controller.Controller, _ tool.Host, clk pageClock, openPath func(string) error) func() {
	return func() {
		if clk.now == nil {
			clk.now = time.Now
		}
		if clk.after == nil {
			clk.after = defaultPageClock().after
		}
		initialSettings := ctrl.Settings()
		initialState := ctrl.Snapshot()
		initialKind := string(controller.SourceDisplay)
		initialRegionDisplay := firstDisplay(initialState.Displays)
		initialWindow := firstWindow(initialState.Windows)
		switch {
		case initialState.Region.Open:
			initialKind = string(controller.SourceRegion)
			initialRegionDisplay = strconv.FormatInt(initialState.Region.Selection.Display.ID, 10)
		case initialState.Phase.Active() && initialState.ActiveSource.Kind != "":
			initialKind = string(initialState.ActiveSource.Kind)
			if initialState.ActiveSource.Kind == controller.SourceWindow {
				initialWindow = strconv.FormatUint(initialState.ActiveSource.WindowID, 10)
			}
		}
		initialElapsed := ""
		if initialState.Phase.Active() && !initialState.StartedAt.IsZero() && !clk.now().Before(initialState.StartedAt) {
			initialElapsed = formatDuration(clk.now().Sub(initialState.StartedAt))
		}
		frameRate := ui.NewSignal(strconv.Itoa(initialSettings.FrameRate))
		showCursor := ui.NewSignal(initialSettings.ShowCursor)
		ready := ui.NewSignal(ctrl.Ready())
		kind := ui.NewSignal(initialKind)
		displayID := ui.NewSignal(firstDisplay(initialState.Displays))
		windowID := ui.NewSignal(initialWindow)
		regionDisplayID := ui.NewSignal(initialRegionDisplay)
		state := ui.NewSignal(&initialState)
		elapsed := ui.NewSignal(initialElapsed)
		actionErr := ui.NewSignal("")
		saveErr := ui.NewSignal("")
		folderErr := ui.NewSignal("")
		var disposed atomic.Bool
		var timerMu sync.Mutex
		var cancelTimer func()
		c := ui.Current()

		var scheduleElapsed func(bool)
		updateElapsed := func() {
			st := ctrl.Snapshot()
			if st.Phase.Active() && !st.StartedAt.IsZero() && !clk.now().Before(st.StartedAt) {
				d := clk.now().Sub(st.StartedAt).Truncate(time.Second)
				components.SetSignal(elapsed, formatDuration(d))
			} else {
				components.SetSignal(elapsed, "")
			}
			scheduleElapsed(st.Phase.Active())
		}
		scheduleElapsed = func(active bool) {
			timerMu.Lock()
			defer timerMu.Unlock()
			if cancelTimer != nil {
				cancelTimer()
				cancelTimer = nil
			}
			if !active || disposed.Load() {
				return
			}
			cancelTimer = clk.after(time.Second, func() {
				if disposed.Load() {
					return
				}
				c.Post(func() {
					if disposed.Load() {
						return
					}
					updateElapsed()
				})
			})
		}

		refresh := func() {
			if disposed.Load() {
				return
			}
			st := ctrl.Snapshot()
			if prev := state.Peek(); prev == nil || !sameViewState(*prev, st) {
				components.SetSignal(state, &st)
			}
			components.SetSignal(ready, ctrl.Ready())
			settings := ctrl.Settings()
			components.SetSignal(frameRate, strconv.Itoa(settings.FrameRate))
			components.SetSignal(showCursor, settings.ShowCursor)
			if !hasDisplay(st.Displays, displayID.Peek()) {
				components.SetSignal(displayID, firstDisplay(st.Displays))
			}
			if !hasDisplay(st.Displays, regionDisplayID.Peek()) {
				components.SetSignal(regionDisplayID, firstDisplay(st.Displays))
			}
			if !hasWindow(st.Windows, windowID.Peek()) {
				components.SetSignal(windowID, firstWindow(st.Windows))
			}
			if st.Phase.Active() && !st.StartedAt.IsZero() && !clk.now().Before(st.StartedAt) {
				components.SetSignal(elapsed, formatDuration(clk.now().Sub(st.StartedAt)))
			} else {
				components.SetSignal(elapsed, "")
			}
			scheduleElapsed(st.Phase.Active())
		}
		unwatch := ctrl.Watch(func() {
			if disposed.Load() {
				return
			}
			c.Post(refresh)
		})
		ui.OnCleanup(func() {
			disposed.Store(true)
			timerMu.Lock()
			if cancelTimer != nil {
				cancelTimer()
				cancelTimer = nil
			}
			timerMu.Unlock()
			unwatch()
		})
		ctrl.RefreshSources()
		scheduleElapsed(initialState.Phase.Active())

		ui.DynamicOn(components.SelectedLanguage, func(string) {
			m := locales.In(components.CurrentLocale())
			components.Page(func() {
				components.PageHeader(components.PageHeaderProps{
					Title:    m.ScrTitle(),
					Subtitle: m.ScrSummary(),
					MetaIcon: components.IconByName("video"),
					Meta: func() string {
						meta := statusLabel(m, *state.Get())
						if text := elapsed.Get(); text != "" {
							meta += " · " + text
						}
						return meta
					},
				})
				components.Scroll(components.Layout{
					FillWidth: true,
					Grow:      true,
					Gap:       components.SpaceMedium,
					PadRight:  14,
				}, func() {
					sourceCard(m, ctrl, state, ready, kind, displayID, windowID, regionDisplayID, actionErr)
					qualityCard(m, ctrl, state, frameRate, showCursor, saveErr, refresh)
					controlCard(m, ctrl, state, ready, kind, displayID, windowID, regionDisplayID, actionErr)
					outputCard(m, state, folderErr, openPath)
					privacyCard(m)
				})
			})
		})
	}
}

func formatDuration(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	d = d.Truncate(time.Second)
	h := int(d / time.Hour)
	m := int(d%time.Hour) / int(time.Minute)
	s := int(d%time.Minute) / int(time.Second)
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

func sameViewState(a, b controller.State) bool {
	a.Settings = controller.Settings{}
	b.Settings = controller.Settings{}
	return reflect.DeepEqual(a, b)
}

func outputFolder(st controller.State) string {
	if st.Output != "" {
		return filepath.Dir(st.Output)
	}
	return st.OutputDir
}

func openOutputFolder(path string, openPath func(string) error) error {
	if path == "" {
		return os.ErrInvalid
	}
	if err := os.MkdirAll(path, 0o755); err != nil {
		return err
	}
	return openPath(path)
}
