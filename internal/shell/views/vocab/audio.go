package vocab

import (
	"context"

	"my-tools/internal/tools/vocab"
)

func (p *vocabPage) playAudio() {
	st := p.ctrl.State()
	if st.PreviewStatus != vocab.PreviewSuccess || st.Preview.Term == "" {
		return
	}
	if p.audio == nil {
		p.sig.audioErr.Set("播放失败：未配置音频服务")
		return
	}
	primary := st.Preview.AudioURL
	fallback := vocab.FallbackSpeechURL(st.Preview.Term)
	if primary == "" {
		primary = fallback
	}
	if primary == "" {
		return
	}
	p.sig.audioErr.Set("")
	go func() {
		err := p.audio.Play(context.Background(), primary)
		if err != nil && fallback != "" && fallback != primary {
			err = p.audio.Play(context.Background(), fallback)
		}
		if p.post == nil {
			return
		}
		p.post(func() {
			if err != nil {
				p.sig.audioErr.Set("播放失败：" + err.Error())
				return
			}
			p.sig.audioErr.Set("")
		})
	}()
}
