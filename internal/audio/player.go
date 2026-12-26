package audio

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	mygoaudio "github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/mp3"
)

const maxAudioBytes = 5 << 20

// Player downloads and plays short pronunciation clips.
type Player struct {
	client *http.Client

	mu      sync.Mutex
	current *mygoaudio.Player
}

func NewPlayer() *Player {
	return &Player{client: &http.Client{Timeout: 10 * time.Second}}
}

func (p *Player) Play(ctx context.Context, rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return errors.New("无效的发音地址")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("下载发音失败：HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAudioBytes+1))
	if err != nil {
		return err
	}
	if len(data) > maxAudioBytes {
		return errors.New("发音文件过大")
	}
	sound, err := mygoaudio.DecodeSound(data)
	if err != nil {
		return fmt.Errorf("无法解码发音：%w", err)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.current != nil {
		p.current.Stop()
	}
	p.current = sound.Play()
	return nil
}
