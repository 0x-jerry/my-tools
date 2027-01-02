package audio

import (
	"encoding/binary"
	"errors"
	"math"
)

const (
	WAVHeaderSize = 44
	MaxPeak       = 0.99
)

func EncodeWAV(samples []float32, rate int) ([]byte, error) {
	if rate <= 0 {
		return nil, errors.New("tts: invalid sample rate")
	}
	if len(samples) == 0 {
		return nil, errors.New("tts: no audio samples")
	}
	var peak float32
	for _, v := range samples {
		if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
			return nil, errors.New("tts: audio contains non-finite samples")
		}
		a := float32(math.Abs(float64(v)))
		if a > peak {
			peak = a
		}
	}
	gain := float32(1)
	if peak > MaxPeak {
		gain = MaxPeak / peak
	}
	dataLen := len(samples) * 2
	out := make([]byte, WAVHeaderSize+dataLen)
	copy(out[0:4], "RIFF")
	binary.LittleEndian.PutUint32(out[4:8], uint32(36+dataLen))
	copy(out[8:12], "WAVE")
	copy(out[12:16], "fmt ")
	binary.LittleEndian.PutUint32(out[16:20], 16)
	binary.LittleEndian.PutUint16(out[20:22], 1)
	binary.LittleEndian.PutUint16(out[22:24], 1)
	binary.LittleEndian.PutUint32(out[24:28], uint32(rate))
	binary.LittleEndian.PutUint32(out[28:32], uint32(rate*2))
	binary.LittleEndian.PutUint16(out[32:34], 2)
	binary.LittleEndian.PutUint16(out[34:36], 16)
	copy(out[36:40], "data")
	binary.LittleEndian.PutUint32(out[40:44], uint32(dataLen))
	for i, v := range samples {
		scaled := float64(v*gain) * 32767
		n := int32(math.Round(scaled))
		if n > 32767 {
			n = 32767
		} else if n < -32768 {
			n = -32768
		}
		binary.LittleEndian.PutUint16(out[WAVHeaderSize+i*2:], uint16(int16(n)))
	}
	return out, nil
}
