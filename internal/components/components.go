// Package components re-exports the application's UI building blocks. Each
// component lives in its own subpackage under internal/components.
package components

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	accent_picker "my-tools/internal/components/accent_picker"
	"my-tools/internal/components/alert"
	animated_icon "my-tools/internal/components/animated_icon"
	"my-tools/internal/components/badge"
	"my-tools/internal/components/button"
	"my-tools/internal/components/card"
	chatbubble "my-tools/internal/components/chat_bubble"
	"my-tools/internal/components/chrome"
	color_picker "my-tools/internal/components/color_picker"
	"my-tools/internal/components/confirm"
	"my-tools/internal/components/datepicker"
	"my-tools/internal/components/disclosure"
	"my-tools/internal/components/empty"
	entry_row "my-tools/internal/components/entry_row"
	"my-tools/internal/components/expandable_card"
	iconpicker "my-tools/internal/components/icon_picker"
	"my-tools/internal/components/icons"
	"my-tools/internal/components/input"
	"my-tools/internal/components/language"
	"my-tools/internal/components/layout"
	"my-tools/internal/components/list"
	listitem "my-tools/internal/components/list_item"
	"my-tools/internal/components/modal"
	"my-tools/internal/components/pagination"
	"my-tools/internal/components/preview"
	"my-tools/internal/components/scroll_pane"
	"my-tools/internal/components/search"
	"my-tools/internal/components/select"
	setting_row_card "my-tools/internal/components/setting_row_card"
	"my-tools/internal/components/sidebar"
	"my-tools/internal/components/text"
	"my-tools/internal/components/theme"
	theme_picker "my-tools/internal/components/theme_picker"
	tool_card "my-tools/internal/components/tool_card"
	"my-tools/internal/components/visual"
	"my-tools/locales"
)

// Theme

func LightTheme() *ui.Theme { return theme.LightTheme() }
func DarkTheme() *ui.Theme  { return theme.DarkTheme() }
func BeigeTheme() *ui.Theme { return theme.BeigeTheme() }
func Install(c *ui.Context) { theme.Install(c) }

type ThemeDefinition = theme.ThemeDef

const (
	ThemeIDLight = theme.IDLight
	ThemeIDBeige = theme.IDBeige
	ThemeIDDark  = theme.IDDark
)

func Themes() []ThemeDefinition { return theme.All() }

func ThemeByID(id string) (ThemeDefinition, bool) { return theme.ByID(id) }

func SelectThemes(lightID, darkID string) { theme.Select(lightID, darkID) }
func SelectAccent(hex string)             { theme.SelectAccentHex(hex) }
func SelectFont(family string)            { theme.SelectFont(family) }
func SelectFontSize(size float32)         { theme.SelectFontSize(size) }

// Language

func Messages() locales.Messages { return language.M() }
func CurrentLocale() string      { return language.CurrentLocale() }
func SelectLanguage(tag string) {
	if tag == "system" {
		tag = ""
	}
	language.Set(tag)
}
func SelectedLanguage() string { return language.Selected() }

type ThemeOption = theme_picker.Option
type ThemePickerProps = theme_picker.Props

func ThemePicker(p ThemePickerProps) ui.Element { return theme_picker.Picker(p) }

type AccentPickerProps = accent_picker.Props

func AccentPicker(p AccentPickerProps) ui.Element { return accent_picker.Picker(p) }

type ColorPickerProps = color_picker.Props

func ColorPicker(p ColorPickerProps) ui.Element { return color_picker.Picker(p) }

// Layout

type Spacing = layout.Spacing
type Layout = layout.Layout

const (
	SpaceNone   = layout.SpaceNone
	SpaceSmall  = layout.SpaceSmall
	SpaceMedium = layout.SpaceMedium
	SpaceLarge  = layout.SpaceLarge
)

func Screen(children func()) ui.Element           { return layout.Screen(children) }
func Column(l Layout, children func()) ui.Element { return layout.Column(l, children) }
func Row(l Layout, children func()) ui.Element    { return layout.Row(l, children) }
func Scroll(l Layout, children func()) ui.Element { return layout.Scroll(l, children) }
func Grid(minWidth, gap float32, children func()) ui.Element {
	return layout.Grid(minWidth, gap, children)
}

type ScrollPaneProps = scroll_pane.Props

func ScrollPane(p ScrollPaneProps) ui.Element      { return scroll_pane.Pane(p) }
func Spacer() ui.Element                           { return layout.Spacer() }
func Divider() ui.Element                          { return layout.Divider() }
func TitleBar(children func()) ui.Element          { return chrome.TitleBar(children) }
func FramelessTitleBar(children func()) ui.Element { return chrome.FramelessTitleBar(children) }
func Brand(title string) ui.Element                { return chrome.Brand(title) }
func BrandMark(size float32) ui.Element            { return chrome.BrandMark(size) }
func Page(children func()) ui.Element              { return chrome.Page(children) }
func PageScroll(children func()) ui.Element        { return chrome.PageScroll(children) }
func PageHeader(p PageHeaderProps) ui.Element      { return chrome.PageHeader(p) }
func WindowSurface(children func()) ui.Element     { return chrome.WindowSurface(children) }

type PageHeaderProps = chrome.PageHeaderProps

// Icons

type AnimatedIconProps = animated_icon.Props
type AnimatedIconEffect = animated_icon.Effect

const (
	AnimatedIconScale  = animated_icon.Scale
	AnimatedIconRotate = animated_icon.Rotate
	AnimatedIconShake  = animated_icon.Shake
	AnimatedIconNudge  = animated_icon.Nudge
)

func AnimatedIcon(p AnimatedIconProps) ui.Element { return animated_icon.AnimatedIcon(p) }

func HomeIcon() *ui.SVG              { return icons.HomeIcon() }
func BookIcon() *ui.SVG              { return icons.BookIcon() }
func NotebookPenIcon() *ui.SVG       { return icons.NotebookPenIcon() }
func GridIcon() *ui.SVG              { return icons.GridIcon() }
func IconByName(name string) *ui.SVG { return icons.ByName(name) }
func LayoutGridCirclesIcon() *ui.SVG { return icons.LayoutGridCirclesIcon() }
func CertificateIcon() *ui.SVG       { return icons.CertificateIcon() }
func ComponentIcon() *ui.SVG         { return icons.ComponentIcon() }
func CopyIcon() *ui.SVG              { return icons.CopyIcon() }
func CopyCheckIcon() *ui.SVG         { return icons.CopyCheckIcon() }
func ScrollTextIcon() *ui.SVG        { return icons.ScrollTextIcon() }
func InfoIcon() *ui.SVG              { return icons.InfoIcon() }
func DocumentIcon() *ui.SVG          { return icons.DocumentIcon() }
func SettingsIcon() *ui.SVG          { return icons.SettingsIcon() }
func DatabaseIcon() *ui.SVG          { return icons.DatabaseIcon() }
func PlusIcon() *ui.SVG              { return icons.PlusIcon() }
func TrashIcon() *ui.SVG             { return icons.TrashIcon() }
func RotateIcon() *ui.SVG            { return icons.RotateIcon() }
func LoaderCircleIcon() *ui.SVG      { return icons.LoaderCircleIcon() }
func ArrowDownToLineIcon() *ui.SVG   { return icons.ArrowDownToLineIcon() }
func PowerIcon() *ui.SVG             { return icons.PowerIcon() }
func ChevronLeftIcon() *ui.SVG       { return icons.ChevronLeftIcon() }
func ChevronRightIcon() *ui.SVG      { return icons.ChevronRightIcon() }
func MoveRightIcon() *ui.SVG         { return icons.MoveRightIcon() }
func PencilIcon() *ui.SVG            { return icons.PencilIcon() }
func SquarePenIcon() *ui.SVG         { return icons.SquarePenIcon() }

// Text

type TextVariant = text.TextVariant

const (
	TextBody     = text.TextBody
	TextStrong   = text.TextStrong
	TextTitle    = text.TextTitle
	TextDisplay  = text.TextDisplay
	TextHeading  = text.TextHeading
	TextMuted    = text.TextMuted
	TextCaption  = text.TextCaption
	TextOverline = text.TextOverline
	TextError    = text.TextError
)

func Text[V ui.StringValue](v V, variant ...TextVariant) ui.Element { return text.Text(v, variant...) }
func TextClamped[V ui.StringValue](v V, maxLines int, variant ...TextVariant) ui.Element {
	return text.TextClamped(v, maxLines, variant...)
}
func Quote[V ui.StringValue](v V) ui.Element { return text.Quote(v) }

// Badge / Visual

type BadgeTone = badge.BadgeTone

const (
	BadgeNeutral = badge.BadgeNeutral
	BadgeAccent  = badge.BadgeAccent
	BadgeSuccess = badge.BadgeSuccess
	BadgeWarning = badge.BadgeWarning
	BadgeDanger  = badge.BadgeDanger
)

func Badge[V ui.StringValue](v V, tone ...BadgeTone) ui.Element { return badge.Badge(v, tone...) }
func GlyphBadge(label string, size float32) ui.Element          { return visual.GlyphBadge(label, size) }
func Glyph(label string, size float32) ui.Element               { return visual.Glyph(label, size) }
func Icon(icon *ui.SVG, size float32) ui.Element                { return visual.Icon(icon, size) }
func SubtleIcon(icon *ui.SVG, size float32) ui.Element          { return visual.SubtleIcon(icon, size) }
func IconBadge(icon *ui.SVG, size float32, attrs ...style.Attr) ui.Element {
	return visual.IconBadge(icon, size, attrs...)
}
func SpinnerBadge(size float32) ui.Element { return visual.SpinnerBadge(size) }

// Card

func FlyoutSurface(children func()) ui.Element { return card.FlyoutSurface(children) }
func Card(children func()) ui.Element          { return card.Card(children) }
func FloatingSurface(children func()) ui.Element {
	return card.FloatingSurface(children)
}
func CardSized(maxWidth float32, children func()) ui.Element {
	return card.CardSized(maxWidth, children)
}
func CardFill(children func()) ui.Element { return card.CardFill(children) }
func SideCard(width func() float32, children func()) ui.Element {
	return card.SideCard(width, children)
}
func CardHeader(children func()) ui.Element { return card.CardHeader(children) }
func CardFooter(children func()) ui.Element { return card.CardFooter(children) }
func Panel(children func()) ui.Element      { return card.Panel(children) }

type DisclosureProps = disclosure.Props

func Disclosure(p DisclosureProps) ui.Element { return disclosure.Disclosure(p) }

type SettingRowCardProps = setting_row_card.SettingRowCardProps

func SettingRowCard(p SettingRowCardProps) ui.Element { return setting_row_card.SettingRowCard(p) }

// Button

type ButtonVariant = button.ButtonVariant
type ButtonProps = button.ButtonProps
type IconButtonProps = button.IconButtonProps

const (
	ButtonPrimary     = button.ButtonPrimary
	ButtonSecondary   = button.ButtonSecondary
	ButtonDanger      = button.ButtonDanger
	ButtonDangerGhost = button.ButtonDangerGhost
	ButtonGhost       = button.ButtonGhost
)

func Button(p ButtonProps) ui.Element         { return button.Button(p) }
func IconButton(p IconButtonProps) ui.Element { return button.IconButton(p) }

// Input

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

// Icon picker

type IconPickerProps = iconpicker.Props

func IconPicker(p IconPickerProps) ui.Element { return iconpicker.Picker(p) }

// Alert / Empty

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

// Sidebar

type SidebarProps = sidebar.SidebarProps
type NavItemProps = sidebar.NavItemProps

func Sidebar(p SidebarProps) ui.Element { return sidebar.Sidebar(p) }
func NavItem(p NavItemProps) ui.Element { return sidebar.NavItem(p) }

// List / Rows

type ListProps[T any, K comparable] = list.ListProps[T, K]
type EntryRowProps = entry_row.EntryRowProps
type ListItemProps = listitem.Props

func List[T any, K comparable](p ListProps[T, K]) ui.Element { return list.List(p) }
func EntryRow(p EntryRowProps) ui.Element                    { return entry_row.EntryRow(p) }
func ListItem(p ListItemProps) ui.Element                    { return listitem.Item(p) }

// Chat

type ChatBubbleRole = chatbubble.Role

type ChatBubbleProps = chatbubble.Props

const (
	ChatRoleUser      = chatbubble.RoleUser
	ChatRoleAssistant = chatbubble.RoleAssistant
)

func ChatBubble(p ChatBubbleProps) ui.Element { return chatbubble.Bubble(p) }

// Composite controls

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

// Confirmation

type ConfirmRequest = confirm.Request
type ConfirmHandler = confirm.Handler
type ConfirmDialogProps = confirm.DialogProps

func ConfirmDialog(p ConfirmDialogProps) { confirm.Dialog(p) }

// Modal

type ModalDialogProps = modal.DialogProps

func ModalDialog(p ModalDialogProps) { modal.Dialog(p) }

// Preview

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

// Icons

func IconNames() []string         { return icons.IconNames() }
func IconExists(name string) bool { return icons.Has(name) }
func LinkIcon() *ui.SVG           { return icons.LinkIcon() }
func ArrowUpIcon() *ui.SVG        { return icons.ArrowUpIcon() }
func ArrowDownIcon() *ui.SVG      { return icons.ArrowDownIcon() }
