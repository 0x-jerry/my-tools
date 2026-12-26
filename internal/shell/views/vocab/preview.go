package vocab

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
	"my-tools/internal/tools/vocab"
)

func (p *vocabPage) preview() {
	snap := p.sig.snap
	ui.Show(func() bool { return snap.Get().PreviewStatus == vocab.PreviewIdle }, func() {
		components.PreviewPlaceholder("输入词条并重新查询后，这里会显示释义与例句。")
	})
	ui.Show(func() bool { return snap.Get().PreviewStatus == vocab.PreviewQuerying }, func() {
		components.Alert(func() string {
			return "正在通过 " + snap.Get().PreviewAdapterName + " 查询…"
		}, components.AlertInfo)
	})
	ui.Show(func() bool { return snap.Get().PreviewStatus == vocab.PreviewNotFound }, func() {
		components.Alert(func() string {
			return "未收录：" + snap.Get().PreviewAdapterName + " 没有找到这个词条，可以切换来源或重试。"
		}, components.AlertInfo)
	})
	ui.Show(func() bool { return snap.Get().PreviewStatus == vocab.PreviewError }, func() {
		components.Alert(func() string {
			return snap.Get().PreviewError
		}, components.AlertError)
	})
	ui.Show(func() bool { return snap.Get().PreviewStatus == vocab.PreviewSuccess }, func() {
		components.PreviewPanel(func() {
			components.PreviewTitleRow(
				func() string { return snap.Get().Preview.Term },
				func() string { return snap.Get().PreviewAdapterName },
			)
			p.audioRow()
			ui.Show(func() bool { return p.sig.audioErr.Get() != "" }, func() {
				components.Text(func() string {
					return p.sig.audioErr.Get()
				}, components.TextError)
			})
			components.Divider()
			components.PreviewSection("释义", func() {
				components.Column(components.Layout{
					FillWidth: true,
					GapPX:     7,
				}, func() {
					ui.For(func() []vocab.Definition {
						return snap.Get().Preview.Definitions
					}, func(d vocab.Definition) string {
						return d.PartOfSpeech + "\x00" + d.Meaning
					}, func(d vocab.Definition) {
						components.DefinitionRow(d.PartOfSpeech, d.Meaning)
					})
				})
			})
			ui.Show(func() bool { return len(snap.Get().Preview.Examples) > 0 }, func() {
				components.Divider()
				components.PreviewSection("例句", func() {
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
	snap := p.sig.snap
	ui.Show(func() bool { return snap.Get().Preview.AudioURL != "" }, func() {
		components.PronounceButton(components.PronounceButtonProps{
			Label: func() string {
				return "播放 " + snap.Get().Preview.Term + " 发音"
			},
			Text: func() string {
				if phonetic := snap.Get().Preview.Phonetic; phonetic != "" {
					return phonetic
				}
				return "播放发音"
			},
			OnClick: p.playAudio,
		})
	}, func() {
		components.Text(func() string {
			return snap.Get().Preview.Phonetic
		}, components.TextMuted)
	})
}
