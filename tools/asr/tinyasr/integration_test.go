package tinyasr

import (
	"encoding/binary"
	"os"
	"strings"
	"testing"
)

func readPCM16WAV(t *testing.T, path string) []float32 {
	pcm := readPCM16(t, path)
	out := make([]float32, len(pcm))
	for i, v := range pcm {
		out[i] = float32(v) / 32768
	}
	return out
}

func readPCM16(t *testing.T, path string) []int16 {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for off := 12; off+8 <= len(data); {
		id := string(data[off : off+4])
		size := int(binary.LittleEndian.Uint32(data[off+4 : off+8]))
		if id == "data" {
			end := off + 8 + size
			if end > len(data) || size%2 != 0 {
				t.Fatalf("invalid WAV data chunk size %d", size)
			}
			raw := data[off+8 : end]
			out := make([]int16, len(raw)/2)
			for i := range out {
				out[i] = int16(binary.LittleEndian.Uint16(raw[i*2 : i*2+2]))
			}
			return out
		}
		off += 8 + size + size%2
	}
	t.Fatal("WAV has no data chunk")
	return nil
}

func TestWasmIntegration(t *testing.T) {
	wasm := os.Getenv("ASR_TEST_WASM")
	model := os.Getenv("ASR_TEST_MODEL")
	vad := os.Getenv("ASR_TEST_VAD")
	wav := os.Getenv("ASR_TEST_WAV")
	if wasm == "" || model == "" || vad == "" || wav == "" {
		t.Skip("set ASR_TEST_WASM, ASR_TEST_MODEL, ASR_TEST_VAD and ASR_TEST_WAV to run")
	}
	lang := os.Getenv("ASR_TEST_LANG")
	if lang == "" {
		lang = "en"
	}
	samples := readPCM16WAV(t, wav)
	e, err := New(wasm)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if err := e.Load(model, vad, lang); err != nil {
		t.Fatal(err)
	}
	f, err := e.StartFile()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(samples); i += 1600 {
		end := min(i+1600, len(samples))
		if err := f.Push(samples[i:end]); err != nil {
			t.Fatal(err)
		}
	}
	text, err := f.Finish()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("transcript: %q", text)
	if strings.TrimSpace(text) == "" {
		t.Fatal("empty transcript")
	}
	if want := os.Getenv("ASR_TEST_CONTAINS"); want != "" && !strings.Contains(strings.ToLower(text), strings.ToLower(want)) {
		t.Fatalf("transcript %q does not contain %q", text, want)
	}
	pcm := readPCM16(t, wav)
	f, err = e.StartFile()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(pcm); i += 1600 {
		end := min(i+1600, len(pcm))
		if err := f.PushPCM16(pcm[i:end]); err != nil {
			t.Fatal(err)
		}
	}
	pcmText, err := f.Finish()
	if err != nil {
		t.Fatal(err)
	}
	if pcmText != text {
		t.Fatalf("PCM16 transcript %q differs from float transcript %q", pcmText, text)
	}
}

func TestWasmStreamingIntegration(t *testing.T) {
	wasm := os.Getenv("ASR_TEST_WASM")
	model := os.Getenv("ASR_TEST_MODEL")
	vad := os.Getenv("ASR_TEST_VAD")
	wav := os.Getenv("ASR_TEST_WAV")
	if wasm == "" || model == "" || vad == "" || wav == "" {
		t.Skip("set ASR_TEST_WASM, ASR_TEST_MODEL, ASR_TEST_VAD and ASR_TEST_WAV to run")
	}
	lang := os.Getenv("ASR_TEST_LANG")
	if lang == "" {
		lang = "en"
	}
	pcm := readPCM16(t, wav)
	e, err := New(wasm)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if err := e.Load(model, vad, lang); err != nil {
		t.Fatal(err)
	}
	s, err := e.Start()
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	var live string
	for i := 0; i < len(pcm); i += 1600 {
		end := min(i+1600, len(pcm))
		if err := s.PushPCM16(pcm[i:end]); err != nil {
			t.Fatal(err)
		}
		if live == "" {
			live = strings.TrimSpace(s.LiveText())
		}
	}
	text, err := s.Finish()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("live: %q, transcript: %q", live, text)
	if strings.TrimSpace(text) == "" {
		t.Fatal("empty transcript")
	}
	if want := os.Getenv("ASR_TEST_CONTAINS"); want != "" && !strings.Contains(strings.ToLower(text), strings.ToLower(want)) {
		t.Fatalf("transcript %q does not contain %q", text, want)
	}
}

func TestWasmLanguageIDIntegration(t *testing.T) {
	wasm := os.Getenv("ASR_TEST_WASM")
	lid := os.Getenv("ASR_TEST_LID")
	vad := os.Getenv("ASR_TEST_VAD")
	wav := os.Getenv("ASR_TEST_WAV")
	if wasm == "" || lid == "" || vad == "" || wav == "" {
		t.Skip("set ASR_TEST_WASM, ASR_TEST_LID, ASR_TEST_VAD and ASR_TEST_WAV to run")
	}
	samples := readPCM16WAV(t, wav)
	e, err := New(wasm)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	if err := e.LoadLanguageID(lid, vad); err != nil {
		t.Fatal(err)
	}
	candidates := []string{"zh-Hans", "en"}
	got, err := e.DetectLanguage(samples, candidates)
	if err != nil {
		t.Fatal(err)
	}
	gotPCM, err := e.DetectLanguagePCM16(readPCM16(t, wav), candidates)
	if err != nil {
		t.Fatal(err)
	}
	if gotPCM != got {
		t.Fatalf("PCM16 detected %q, float detected %q", gotPCM, got)
	}
	t.Logf("detected language: %q", got)
	if want := os.Getenv("ASR_TEST_LANG"); want != "" && got != want {
		t.Fatalf("detected %q, want %q", got, want)
	}
}
