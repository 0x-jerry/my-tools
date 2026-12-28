package content

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tools/vocab/controller"
)

var openSourceURL = func(url string) {
	if err := mygo.Shell.OpenExternal(url); err != nil {
		log.Printf("vocab: open source page: %v", err)
	}
}

func (p *vocabPage) preview() {
	m := toolMessages()
	snap := p.sig.snap
	ui.Show(func() bool { return snap.Get().PreviewStatus == controller.PreviewIdle }, func() {
		components.PreviewPlaceholder(m.VocabPreviewPlaceholder())
	})
	ui.Show(func() bool { return snap.Get().PreviewStatus == controller.PreviewQuerying }, func() {
		components.Alert(func() string {
			s := snap.Get()
			return m.VocabPreviewQuerying(localizedAdapterName(s.PreviewAdapterID, s.PreviewAdapterName, m))
		}, components.AlertInfo)
	})
	ui.Show(func() bool { return snap.Get().PreviewStatus == controller.PreviewNotFound }, func() {
		components.Alert(func() string {
			s := snap.Get()
			return m.VocabPreviewNotFound(localizedAdapterName(s.PreviewAdapterID, s.PreviewAdapterName, m))
		}, components.AlertInfo)
	})
	ui.Show(func() bool { return snap.Get().PreviewStatus == controller.PreviewError }, func() {
		components.Alert(func() string {
			return snap.Get().PreviewError
		}, components.AlertError)
	})
	ui.Show(func() bool { return snap.Get().PreviewStatus == controller.PreviewSuccess }, func() {
		components.PreviewPanel(func() {
			components.PreviewTitleRow(components.PreviewTitleRowProps{
				Term: func() string { return snap.Get().Preview.Term },
				Source: func() string {
					s := snap.Get()
					return localizedAdapterName(s.PreviewAdapterID, s.PreviewAdapterName, m)
				},
				SourceURL:    p.ctrl.PreviewSourceURL,
				OnOpenSource: openSourceURL,
			})
			p.audioRow()
			ui.Show(func() bool { return p.sig.audioErr.Get() != "" }, func() {
				components.Text(func() string {
					return p.sig.audioErr.Get()
				}, components.TextError)
			})
			components.Divider()
			components.PreviewSection(m.VocabPreviewDefinitions(), func() {
				components.Column(components.Layout{
					FillWidth: true,
					GapPX:     7,
				}, func() {
					ui.For(func() []controller.Definition {
						return snap.Get().Preview.Definitions
					}, func(d controller.Definition) string {
						return d.PartOfSpeech + "\x00" + d.Meaning
					}, func(d controller.Definition) {
						components.DefinitionRow(d.PartOfSpeech, d.Meaning)
					})
				})
			})
			ui.Show(func() bool { return len(snap.Get().Preview.Examples) > 0 }, func() {
				components.Divider()
				components.PreviewSection(m.VocabPreviewExamples(), func() {
					components.Column(components.Layout{
						FillWidth: true,
						GapPX:     7,
					}, func() {
						ui.For(func() []string {
							return snap.Get().Preview.Examples
						}, func(example string) string { return example }, func(example string) {
							components.Quote(example)
						})
					})
				})
			})
		})
	})
}

func (p *vocabPage) audioRow() {
	m := toolMessages()
	snap := p.sig.snap
	ui.Show(func() bool { return snap.Get().Preview.Term != "" }, func() {
		components.PronounceButton(components.PronounceButtonProps{
			Label: func() string {
				return m.VocabPlayTerm(snap.Get().Preview.Term)
			},
			Text: func() string {
				if phonetic := snap.Get().Preview.Phonetic; phonetic != "" {
					return phonetic
				}
				return m.VocabPlayAudio()
			},
			OnClick: p.playAudio,
		})
	})
}
