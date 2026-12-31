package components

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/alert"
	"my-tools/internal/components/empty"
	iconpicker "my-tools/internal/components/icon_picker"
	"my-tools/internal/components/input"
)

type TextInputProps = input.TextInputProps
type TextAreaProps = input.TextAreaProps
type ComposerProps = input.ComposerProps
type SecretInputProps = input.SecretInputProps
type CheckboxProps = input.CheckboxProps
type SwitchProps = input.SwitchProps
type ShortcutRecorderProps = input.ShortcutRecorderProps
type CheckCardProps = input.CheckCardProps
type SegmentedOption = input.SegmentedOption
type SegmentedProps = input.SegmentedProps
type FieldProps = input.FieldProps
type FormRowProps = input.FormRowProps

func TextInput(p TextInputProps) ui.Element               { return input.TextInput(p) }
func TextArea(p TextAreaProps) ui.Element                 { return input.TextArea(p) }
func Composer(p ComposerProps) ui.Element                 { return input.Composer(p) }
func SecretInput(p SecretInputProps) ui.Element           { return input.SecretInput(p) }
func Checkbox(p CheckboxProps) ui.Element                 { return input.Checkbox(p) }
func Switch(p SwitchProps) ui.Element                     { return input.Switch(p) }
func ShortcutRecorder(p ShortcutRecorderProps) ui.Element { return input.ShortcutRecorder(p) }
func CheckCard(p CheckCardProps) ui.Element               { return input.CheckCard(p) }
func Segmented(p SegmentedProps) ui.Element               { return input.Segmented(p) }
func Field(p FieldProps) ui.Element                       { return input.Field(p) }
func FormRow(p FormRowProps) ui.Element                   { return input.FormRow(p) }

type IconPickerProps = iconpicker.Props

func IconPicker(p IconPickerProps) ui.Element { return iconpicker.Picker(p) }

type AlertKind = alert.AlertKind

const (
	AlertInfo  = alert.AlertInfo
	AlertError = alert.AlertError
)

func Alert[V ui.StringValue](message V, kind ...AlertKind) ui.Element {
	return alert.Alert(message, kind...)
}

type EmptyStateProps = empty.EmptyStateProps

func EmptyState(p EmptyStateProps) ui.Element { return empty.EmptyState(p) }
