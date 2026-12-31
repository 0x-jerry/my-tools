package content

import (
	"fmt"
	"strconv"

	"my-tools/internal/components"
	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/locales"
)

func startSelected(ctrl *controller.Controller, kind, display, window string) error {
	switch controller.SourceKind(kind) {
	case controller.SourceDisplay:
		id, err := strconv.ParseInt(display, 10, 64)
		if err != nil {
			return controller.ErrSourceMissing
		}
		return ctrl.Start(controller.Source{Kind: controller.SourceDisplay, DisplayID: id})
	case controller.SourceWindow:
		id, err := strconv.ParseUint(window, 10, 64)
		if err != nil {
			return controller.ErrSourceMissing
		}
		return ctrl.Start(controller.Source{Kind: controller.SourceWindow, WindowID: id})
	default:
		return controller.ErrSourceMissing
	}
}

func displayOptions(m locales.Messages, displays []regionDisplay) []components.SelectOption {
	out := make([]components.SelectOption, 0, len(displays))
	for i, d := range displays {
		out = append(out, components.SelectOption{Value: strconv.FormatInt(d.ID, 10), Label: fmt.Sprintf("%s %d", m.ScrDisplayOption(), i+1)})
	}
	return out
}

func windowOptions(m locales.Messages, windows []controller.Window) []components.SelectOption {
	out := make([]components.SelectOption, 0, len(windows))
	for _, w := range windows {
		label := w.Title
		if label == "" {
			label = w.App
		}
		if label == "" {
			label = fmt.Sprintf("%s %d", m.ScrWindowLabel(), w.ID)
		}
		out = append(out, components.SelectOption{Value: strconv.FormatUint(w.ID, 10), Label: label})
	}
	return out
}

func hasDisplay(displays []regionDisplay, id string) bool {
	for _, d := range displays {
		if strconv.FormatInt(d.ID, 10) == id {
			return true
		}
	}
	return false
}

func firstDisplay(displays []regionDisplay) string {
	if len(displays) == 0 {
		return ""
	}
	return strconv.FormatInt(displays[0].ID, 10)
}

func hasWindow(windows []controller.Window, id string) bool {
	for _, w := range windows {
		if strconv.FormatUint(w.ID, 10) == id {
			return true
		}
	}
	return false
}

func firstWindow(windows []controller.Window) string {
	if len(windows) == 0 {
		return ""
	}
	return strconv.FormatUint(windows[0].ID, 10)
}

func statusLabel(m locales.Messages, st controller.State) string {
	switch st.Phase {
	case controller.PhaseStarting:
		return m.ScrStatusStarting()
	case controller.PhaseRecording:
		return m.ScrStatusRecording()
	case controller.PhaseFinalizing:
		return m.ScrStatusFinalizing()
	case controller.PhaseFailed:
		return m.ScrStatusFailed()
	default:
		return m.ScrStatusIdle()
	}
}
