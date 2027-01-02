package mili

import (
	"context"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestEngineWithInstalledAssets(t *testing.T) {
	dir := os.Getenv("TTS_TEST_DIR")
	if dir == "" {
		t.Skip("set TTS_TEST_DIR to a directory with mili.wasm, yomi.gguf, trunk.gguf and voice film files")
	}
	cat := DefaultCatalog()
	adapters := map[string]string{}
	for _, v := range cat.Voices {
		adapters[v.ID] = filepath.Join(dir, v.ID+".film.gguf")
	}
	eng, err := NewEngine(Paths{
		Wasm:     filepath.Join(dir, "mili.wasm"),
		Yomi:     filepath.Join(dir, "yomi.gguf"),
		Trunk:    filepath.Join(dir, "trunk.gguf"),
		Adapters: adapters,
	}, cat)
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	for _, text := range []string{"你好。", "Hello world."} {
		samples, rate, err := eng.Synthesize(context.Background(), text, "suqing", 1.0)
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		if rate != SampleRate || len(samples) == 0 {
			t.Fatalf("%q: rate=%d samples=%d", text, rate, len(samples))
		}
		for _, v := range samples {
			if v != v || v > 10 || v < -10 {
				t.Fatalf("%q: bad sample %v", text, v)
			}
		}
	}
}

func TestEngineMatchesOfficialReference(t *testing.T) {
	dir := os.Getenv("TTS_TEST_DIR")
	wavPath := os.Getenv("TTS_REFERENCE_WAV")
	text := os.Getenv("TTS_REFERENCE_TEXT")
	if dir == "" || wavPath == "" || text == "" {
		t.Skip("set TTS_TEST_DIR, TTS_REFERENCE_WAV and TTS_REFERENCE_TEXT to compare with a reference clip")
	}
	ref, err := readReferenceWAV(wavPath)
	if err != nil {
		t.Fatal(err)
	}
	cat := DefaultCatalog()
	adapters := map[string]string{}
	for _, v := range cat.Voices {
		adapters[v.ID] = filepath.Join(dir, v.ID+".film.gguf")
	}
	eng, err := NewEngine(Paths{
		Wasm:     filepath.Join(dir, "mili.wasm"),
		Yomi:     filepath.Join(dir, "yomi.gguf"),
		Trunk:    filepath.Join(dir, "trunk.gguf"),
		Adapters: adapters,
	}, cat)
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	out, _, err := eng.Synthesize(context.Background(), text, "suqing", 1.0)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != len(ref) {
		t.Fatalf("length mismatch: got %d, want %d", len(out), len(ref))
	}
	var dot, nr, no float64
	for i := range ref {
		dot += float64(ref[i]) * float64(out[i])
		nr += float64(ref[i]) * float64(ref[i])
		no += float64(out[i]) * float64(out[i])
	}
	cos := dot / math.Sqrt(nr*no)
	if cos < 0.95 {
		t.Fatalf("cosine similarity %.4f < 0.95", cos)
	}
}

func readReferenceWAV(path string) ([]float32, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	for off := 12; off+8 <= len(data); {
		id := string(data[off : off+4])
		size := int(binary.LittleEndian.Uint32(data[off+4 : off+8]))
		if id == "data" {
			n := size / 2
			out := make([]float32, n)
			for i := range out {
				v := int16(binary.LittleEndian.Uint16(data[off+8+i*2 : off+10+i*2]))
				out[i] = float32(v) / 32768
			}
			return out, nil
		}
		off += 8 + size + size%2
	}
	return nil, os.ErrInvalid
}
