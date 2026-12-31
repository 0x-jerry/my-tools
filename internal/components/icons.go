package components

import (
	"github.com/egoist/mygo/ui"

	animated_icon "my-tools/internal/components/animated_icon"
	"my-tools/internal/components/icons"
)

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

func IconNames() []string         { return icons.IconNames() }
func IconExists(name string) bool { return icons.Has(name) }
func LinkIcon() *ui.SVG           { return icons.LinkIcon() }
func ArrowUpIcon() *ui.SVG        { return icons.ArrowUpIcon() }
func ArrowDownIcon() *ui.SVG      { return icons.ArrowDownIcon() }
