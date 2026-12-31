package content

import (
	"errors"
	"strings"

	"my-tools/tools/screen-recorder/controller"
	"my-tools/tools/screen-recorder/locales"
	"my-tools/tools/screen-recorder/region"
)

type regionDisplay = region.Display

func actionError(m locales.Messages, err error) string {
	switch {
	case errors.Is(err, controller.ErrNotReady):
		return m.ScrErrorNotReady()
	case errors.Is(err, controller.ErrBusy), errors.Is(err, controller.ErrRegionLocked):
		return m.ScrErrorBusy()
	case errors.Is(err, controller.ErrSourceMissing), errors.Is(err, controller.ErrRegionClosed),
		errors.Is(err, controller.ErrNoDisplay):
		return m.ScrErrorSource()
	default:
		return m.ScrErrorGeneric()
	}
}

func errorText(m locales.Messages, kind controller.ErrorKind, detail string) string {
	var text string
	switch kind {
	case controller.ErrorCapture:
		text = m.ScrErrorCapture()
	case controller.ErrorEncoder:
		text = m.ScrErrorEncoder()
	case controller.ErrorOutput:
		text = m.ScrErrorOutput()
	case controller.ErrorEncode:
		text = m.ScrErrorEncode()
	case controller.ErrorSource:
		text = m.ScrErrorSource()
	case controller.ErrorNoFrames:
		text = m.ScrErrorNoFrames()
	case controller.ErrorUnsupported:
		text = m.ScrErrorUnsupported()
	default:
		text = m.ScrErrorGeneric()
	}
	if detail != "" {
		return m.ScrErrorDetail(strings.TrimRight(text, "。."), detail)
	}
	return text
}
