package tinyasr

import (
	"encoding/binary"
	"errors"
	"math"
)

const scratchSamples = 4096

func (e *Engine) writeSamplesFloat32(ptr uint32, samples []float32) error {
	if e.scratch == nil {
		e.scratch = make([]byte, scratchSamples*4)
	}
	for len(samples) > 0 {
		n := min(len(samples), scratchSamples)
		buf := e.scratch[:n*4]
		for i, v := range samples[:n] {
			binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(v))
		}
		if !e.mem.Write(ptr, buf) {
			return errors.New("tinyasr: audio write out of memory bounds")
		}
		ptr += uint32(n * 4)
		samples = samples[n:]
	}
	return nil
}

func (e *Engine) writeSamplesPCM16(ptr uint32, samples []int16) error {
	if e.scratch == nil {
		e.scratch = make([]byte, scratchSamples*4)
	}
	for len(samples) > 0 {
		n := min(len(samples), scratchSamples)
		buf := e.scratch[:n*4]
		for i, v := range samples[:n] {
			binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(float32(v)/32768))
		}
		if !e.mem.Write(ptr, buf) {
			return errors.New("tinyasr: audio write out of memory bounds")
		}
		ptr += uint32(n * 4)
		samples = samples[n:]
	}
	return nil
}
