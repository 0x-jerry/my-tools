package components

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/confirm"
	"my-tools/internal/components/datepicker"
	"my-tools/internal/components/expandable_card"
	"my-tools/internal/components/modal"
	"my-tools/internal/components/pagination"
	"my-tools/internal/components/preview"
	"my-tools/internal/components/search"
	selectbox "my-tools/internal/components/select"
	tool_card "my-tools/internal/components/tool_card"
)

type ToolCardProps = tool_card.ToolCardProps
type ExpandableCardProps = expandable_card.Props
type SearchInputProps = search.SearchInputProps
type SelectOption = selectbox.SelectOption
type SelectProps = selectbox.SelectProps
type DatePickerProps = datepicker.DatePickerProps
type PaginationProps = pagination.PaginationProps

func ToolCard(p ToolCardProps) ui.Element             { return tool_card.ToolCard(p) }
func ExpandableCard(p ExpandableCardProps) ui.Element { return expandable_card.ExpandableCard(p) }
func SearchInput(p SearchInputProps) ui.Element       { return search.SearchInput(p) }
func Select(p SelectProps) ui.Element                 { return selectbox.Select(p) }
func DatePicker(p DatePickerProps) ui.Element         { return datepicker.DatePicker(p) }
func Pagination(p PaginationProps) ui.Element         { return pagination.Pagination(p) }

type ConfirmRequest = confirm.Request
type ConfirmHandler = confirm.Handler
type ConfirmDialogProps = confirm.DialogProps

func ConfirmDialog(p ConfirmDialogProps) { confirm.Dialog(p) }

type ModalDialogProps = modal.DialogProps

func ModalDialog(p ModalDialogProps) { modal.Dialog(p) }

type FormNoteProps = preview.FormNoteProps
type PronounceButtonProps = preview.PronounceButtonProps

type PreviewTitleRowProps = preview.PreviewTitleRowProps

func PreviewPanel(children func()) ui.Element           { return preview.PreviewPanel(children) }
func PreviewTitleRow(p PreviewTitleRowProps) ui.Element { return preview.PreviewTitleRow(p) }
func PreviewSection(title string, children func()) ui.Element {
	return preview.PreviewSection(title, children)
}
func DefinitionRow(part, meaning string) ui.Element     { return preview.DefinitionRow(part, meaning) }
func PreviewPlaceholder(message string) ui.Element      { return preview.PreviewPlaceholder(message) }
func FormNote(p FormNoteProps) ui.Element               { return preview.FormNote(p) }
func PronounceButton(p PronounceButtonProps) ui.Element { return preview.PronounceButton(p) }
