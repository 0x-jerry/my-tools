package views

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tools/vocab"
)

func renderVocabPreview(snap *ui.Signal[vocab.State]) func() {
	return func() {
		components.Panel(func() {
			components.Row(components.Layout{Fill: true, Gap: components.SpaceSmall}, func() {
				components.Text(func() string {
					return snap.Get().Preview.Term
				}, components.TextTitle)
				ui.Show(func() bool { return snap.Get().Preview.Phonetic != "" }, func() {
					components.Badge(func() string {
						return snap.Get().Preview.Phonetic
					}, components.BadgeAccent)
				})
			})
			components.Row(components.Layout{Fill: true, Gap: components.SpaceSmall}, func() {
				components.Badge(func() string {
					return "来源：" + snap.Get().PreviewAdapterName
				}, components.BadgeNeutral)
			})
			ui.Show(func() bool { return snap.Get().Preview.AudioURL != "" }, func() {
				components.Text(func() string {
					return "发音：" + snap.Get().Preview.AudioURL
				}, components.TextCaption)
			})
			components.Divider()
			components.Text("释义", components.TextOverline)
			components.Column(components.Layout{Gap: components.SpaceSmall}, func() {
				ui.For(func() []vocab.Definition {
					return snap.Get().Preview.Definitions
				}, func(d vocab.Definition) string {
					return d.PartOfSpeech + "\x00" + d.Meaning
				}, func(d vocab.Definition) {
					components.Row(components.Layout{Fill: true, Gap: components.SpaceSmall}, func() {
						if d.PartOfSpeech != "" {
							components.Badge(d.PartOfSpeech, components.BadgeAccent)
						}
						components.Text(d.Meaning, components.TextBody)
					})
				})
			})
			ui.Show(func() bool { return len(snap.Get().Preview.Examples) > 0 }, func() {
				components.Divider()
				components.Text("例句", components.TextOverline)
				components.Column(components.Layout{Gap: components.SpaceSmall}, func() {
					ui.For(func() []string {
						return snap.Get().Preview.Examples
					}, func(ex string) string { return ex }, func(ex string) {
						components.Quote(ex)
					})
				})
			})
		})
	}
}
