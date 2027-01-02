package audio

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestEncodeWAV(t *testing.T) {
	wav, err := EncodeWAV([]float32{0, 0.5, -0.5}, 24000)
	if err != nil {
		t.Fatal(err)
	}
	if len(wav) != WAVHeaderSize+6 {
		t.Fatalf("len = %d", len(wav))
	}
	if string(wav[0:4]) != "RIFF" || string(wav[8:12]) != "WAVE" || string(wav[36:40]) != "data" {
		t.Fatal("bad header")
	}
	if got := binary.LittleEndian.Uint32(wav[24:28]); got != 24000 {
		t.Fatalf("rate = %d", got)
	}
	if got := int16(binary.LittleEndian.Uint16(wav[44:])); got != 0 {
		t.Fatalf("sample0 = %d", got)
	}
	if got := int16(binary.LittleEndian.Uint16(wav[46:])); got < 16000 || got > 17000 {
		t.Fatalf("sample1 = %d", got)
	}
}

func TestEncodeWAVRejectsBadSamples(t *testing.T) {
	if _, err := EncodeWAV(nil, 24000); err == nil {
		t.Fatal("empty samples accepted")
	}
	if _, err := EncodeWAV([]float32{float32(math.NaN())}, 24000); err == nil {
		t.Fatal("NaN accepted")
	}
	if _, err := EncodeWAV([]float32{1}, 0); err == nil {
		t.Fatal("bad rate accepted")
	}
}

func TestEncodeWAVScalesPeak(t *testing.T) {
	wav, err := EncodeWAV([]float32{2.0, -2.0}, 24000)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 2 {
		got := int32(int16(binary.LittleEndian.Uint16(wav[44+i*2:])))
		if got == 0 || got > 32767 || got < -32768 || (i == 0) != (got > 0) {
			t.Fatalf("sample %d = %d", i, got)
		}
	}
}
