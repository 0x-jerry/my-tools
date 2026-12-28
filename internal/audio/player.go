package audio

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"

	mygoaudio "github.com/egoist/mygo/audio"
	_ "github.com/egoist/mygo/audio/mp3"

	"my-tools/locales"
)

const maxAudioBytes = 5 << 20

type speechRunner func(ctx context.Context, lang, text string) error

type clipPlayer interface {
	Play()
	Stop()
	Close()
	OnEnd(func()) func()
}

type clipOpener func(io.ReadSeeker) (clipPlayer, error)

// Player plays remote pronunciation clips and local Windows speech.
type Player struct {
	client *http.Client

	mu           sync.Mutex
	current      clipPlayer
	currentOff   func()
	openClip     clipOpener
	speechCancel context.CancelFunc
	speechSeq    uint64
	runSpeech    speechRunner
}

func NewPlayer() *Player {
	return &Player{client: &http.Client{Timeout: 10 * time.Second}, openClip: openAudioClip}
}

func openAudioClip(r io.ReadSeeker) (clipPlayer, error) {
	p, err := mygoaudio.OpenStream(r)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// Close stops playback and releases the current clip and its decoder.
func (p *Player) Close() error {
	p.mu.Lock()
	p.stopLocked()
	p.mu.Unlock()
	return nil
}

func (p *Player) Play(ctx context.Context, rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return errors.New(locales.AudioInvalidURL())
	}
	switch strings.ToLower(u.Scheme) {
	case "speech":
		text := strings.TrimPrefix(u.Path, "/")
		if strings.TrimSpace(u.Host) == "" || text == "" {
			return errors.New(locales.AudioInvalidURL())
		}
		return p.playSpeech(ctx, u.Host, text)
	case "http", "https":
		if u.Host == "" {
			return errors.New(locales.AudioInvalidURL())
		}
		return p.playHTTP(ctx, u.String())
	default:
		return errors.New(locales.AudioInvalidURL())
	}
}

func (p *Player) playHTTP(ctx context.Context, target string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return errors.New(locales.AudioDownloadFailed(resp.StatusCode))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAudioBytes+1))
	if err != nil {
		return err
	}
	if len(data) > maxAudioBytes {
		return errors.New(locales.AudioTooLarge())
	}
	openClip := p.openClip
	if openClip == nil {
		openClip = openAudioClip
	}
	sound, err := openClip(bytes.NewReader(data))
	if err != nil {
		return errors.New(locales.AudioDecodeFailed(err.Error()))
	}
	p.mu.Lock()
	p.startCurrentLocked(sound)
	p.mu.Unlock()
	sound.Play()
	return nil
}

func (p *Player) playSpeech(ctx context.Context, lang, text string) error {
	runner := p.runSpeech
	if runner == nil {
		runner = speakWindows
	}
	speechCtx, cancel := context.WithCancel(ctx)
	p.mu.Lock()
	p.stopCurrentLocked()
	if p.speechCancel != nil {
		p.speechCancel()
	}
	p.speechCancel = cancel
	p.speechSeq++
	seq := p.speechSeq
	p.mu.Unlock()

	err := runner(speechCtx, lang, text)
	cancelled := speechCtx.Err() != nil

	p.mu.Lock()
	if p.speechSeq == seq {
		p.speechCancel = nil
	}
	p.mu.Unlock()
	cancel()
	if err != nil && cancelled {
		return nil
	}
	return err
}

func (p *Player) startCurrentLocked(player clipPlayer) {
	p.stopCurrentLocked()
	p.current = player
	p.currentOff = player.OnEnd(func() { p.finished(player) })
}

func (p *Player) finished(player clipPlayer) {
	p.mu.Lock()
	if p.current != player {
		p.mu.Unlock()
		return
	}
	off := p.currentOff
	p.current = nil
	p.currentOff = nil
	p.mu.Unlock()
	if off != nil {
		off()
	}
	player.Close()
}

func (p *Player) stopCurrentLocked() {
	player := p.current
	off := p.currentOff
	p.current = nil
	p.currentOff = nil
	if off != nil {
		off()
	}
	if player != nil {
		player.Stop()
		player.Close()
	}
}

func (p *Player) stopLocked() {
	p.stopCurrentLocked()
	if p.speechCancel != nil {
		p.speechCancel()
		p.speechCancel = nil
	}
	p.speechSeq++
}

const windowsSpeechScript = `$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Speech
$synth = New-Object System.Speech.Synthesis.SpeechSynthesizer
$want = $env:MYTOOLS_SPEECH_LANG
if ($want) {
  $voice = $synth.GetInstalledVoices() | Where-Object { $_.VoiceInfo.Culture.Name -eq $want } | Select-Object -First 1
  if ($voice) { $synth.SelectVoice($voice.VoiceInfo.Name) }
}
$synth.Speak($env:MYTOOLS_SPEECH_TEXT)`

func speakWindows(ctx context.Context, lang, text string) error {
	if runtime.GOOS != "windows" {
		return errors.New(locales.AudioSpeechUnsupported())
	}
	exe, err := exec.LookPath("powershell.exe")
	if err != nil {
		return errors.New(locales.AudioSpeechServiceMissing(err.Error()))
	}
	cmd := exec.CommandContext(ctx, exe, "-NoProfile", "-NonInteractive", "-Command", windowsSpeechScript)
	hideCommandWindow(cmd)
	cmd.Env = append(os.Environ(),
		"MYTOOLS_SPEECH_LANG="+lang,
		"MYTOOLS_SPEECH_TEXT="+text,
	)
	var stderr bytes.Buffer
	cmd.Stdout = io.Discard
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		detail := strings.TrimSpace(stderr.String())
		if detail != "" {
			log.Printf("audio: speech failed: %s", detail)
			return errors.New(locales.AudioSpeechFailed(detail))
		}
		log.Printf("audio: speech failed: %v", err)
		return errors.New(locales.AudioSpeechFailed(err.Error()))
	}
	return nil
}
