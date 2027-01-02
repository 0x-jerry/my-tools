package components

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components/button"
	"my-tools/internal/components/card"
	"my-tools/internal/components/disclosure"
	setting_row_card "my-tools/internal/components/setting_row_card"
)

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
func CardRow(children func()) ui.Element      { return card.Row(children) }

type CardGroupProps = card.GroupProps

func CardGroup(p CardGroupProps) ui.Element { return card.Group(p) }

func CardRowList(maxHeight float32, children func()) ui.Element {
	return card.RowList(maxHeight, children)
}
