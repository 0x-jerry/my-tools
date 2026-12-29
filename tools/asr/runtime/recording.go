package runtime

import (
	"errors"
	"fmt"
	"strings"

	"my-tools/tools/asr/assets"
	"my-tools/tools/asr/controller"
	"my-tools/tools/asr/platform"
)

const (
	maxRecordSamples = 120 * 16000
	pushChunkSamples = 16000
)

func (r *Runtime) appendAudio(chunk []int16) {
	remaining := maxRecordSamples - len(r.buffer)
	if remaining <= 0 {
		return
	}
	if len(chunk) > remaining {
		chunk = chunk[:remaining]
	}
	r.buffer = append(r.buffer, chunk...)
}

func (r *Runtime) startRecording(target uintptr) {
	if !r.allowed.Load() || r.recording || r.stopping.Load() {
		return
	}
	lang, plan, err := r.recordingPlan()
	if err != nil {
		r.reportError(err)
		return
	}
	stream, err := r.capture.Start()
	if err != nil {
		r.reportError(err)
		return
	}
	r.allowed.Store(false)
	r.stream = stream
	r.chunks = stream.Chunks()
	r.target = target
	r.recordLang = lang
	r.buffer = nil
	r.recording = true
	r.gen++
	gen := r.gen
	if r.maxRecord > 0 {
		r.timerStop = r.schedule(r.maxRecord, func() {
			select {
			case r.control <- controlMsg{kind: controlStop, gen: gen}:
			case <-r.quit:
			}
		})
	}
	r.ctrl.SetRuntimeState(controller.PhaseRecording, "", "")
	r.startPrep(plan)
}

func (r *Runtime) stopTimer() {
	if r.timerStop != nil {
		r.timerStop()
		r.timerStop = nil
	}
}

func (r *Runtime) stopRecording(gen uint64) {
	if !r.recording || r.stream == nil {
		return
	}
	if gen != 0 && gen != r.gen {
		return
	}
	r.stopTimer()
	r.recording = false
	r.chunks = nil
	r.allowed.Store(false)
	r.ctrl.SetRuntimeState(controller.PhaseTranscribing, "", "")
	stream := r.stream
	r.stream = nil
	stream.Stop()
	for chunk := range stream.Chunks() {
		r.appendAudio(chunk)
	}
	prep := r.waitPrep()
	if err := stream.Err(); err != nil {
		r.failRecording(err)
		return
	}
	if prep.err != nil {
		r.failRecording(prep.err)
		return
	}
	lang := r.recordLang
	if lang == controller.LanguageAuto {
		chosen, ok, err := r.detectLanguage()
		if err != nil {
			r.failRecording(err)
			return
		}
		if !ok {
			r.releaseEngine()
			r.ctrl.SetRuntimeState(controller.PhaseReady, "", "")
			r.allowed.Store(true)
			r.finishPending()
			return
		}
		lang = chosen
	}
	if r.loadedLang != lang {
		if r.lidReady {
			r.engine.UnloadLanguageID()
			r.lidReady = false
		}
		if err := r.loadModel(lang); err != nil {
			r.failRecording(err)
			return
		}
		r.loadedLang = lang
	}
	session, err := r.engine.Start()
	if err != nil {
		r.failRecording(err)
		return
	}
	samples := r.buffer
	r.buffer = nil
	for off := 0; off < len(samples); off += pushChunkSamples {
		end := min(off+pushChunkSamples, len(samples))
		if err := session.Push(samples[off:end]); err != nil {
			_ = session.Close()
			r.failRecording(err)
			return
		}
	}
	text, err := session.Finish()
	if err != nil {
		r.failRecording(err)
		return
	}
	text = strings.TrimSpace(text)
	if r.stopping.Load() {
		return
	}
	if text != "" {
		r.ctrl.SetLastText(text)
	}
	if text == "" {
		r.releaseEngine()
		r.ctrl.SetRuntimeState(controller.PhaseReady, "", "")
		r.allowed.Store(true)
		r.finishPending()
		return
	}
	r.ctrl.SetRuntimeState(controller.PhaseInjecting, "", "")
	notice := ""
	injectErr := r.injector.Type(r.target, text)
	if errors.Is(injectErr, platform.ErrTargetChanged) {
		notice = "target-changed"
		injectErr = nil
	}
	r.releaseEngine()
	if injectErr != nil {
		r.ctrl.SetRuntimeState(controller.PhaseError, "", injectErr.Error())
	} else {
		r.ctrl.SetRuntimeState(controller.PhaseReady, notice, "")
	}
	r.allowed.Store(true)
	r.finishPending()
}

func (r *Runtime) detectLanguage() (string, bool, error) {
	installed := r.ctrl.InstalledModels()
	if len(installed) == 0 {
		return "", false, assets.ErrIncomplete
	}
	if len(installed) == 1 {
		return installed[0], true, nil
	}
	catalog := r.ctrl.Catalog()
	candidates := make([]string, 0, len(installed))
	byCode := make(map[string]string, len(installed))
	for _, id := range installed {
		spec, ok := catalog.Models[id]
		if !ok {
			continue
		}
		code := spec.DetectCode
		if code == "" {
			code = spec.Language
		}
		if code == "" {
			code = id
		}
		candidates = append(candidates, code)
		byCode[strings.ToLower(code)] = id
	}
	if len(candidates) == 0 {
		return "", false, assets.ErrIncomplete
	}
	detected, err := r.engine.DetectLanguage(r.buffer, candidates)
	if err != nil {
		return "", false, err
	}
	if detected == "" {
		return "", false, nil
	}
	lower := strings.ToLower(detected)
	if id, ok := byCode[lower]; ok {
		return id, true, nil
	}
	for code, id := range byCode {
		if strings.HasPrefix(code, lower+"-") || strings.HasPrefix(lower, code+"-") {
			return id, true, nil
		}
	}
	return "", false, fmt.Errorf("asr: unsupported detected language %q", detected)
}

func (r *Runtime) failRecording(err error) {
	r.buffer = nil
	r.unloadEngine()
	r.ctrl.SetRuntimeState(controller.PhaseError, "", err.Error())
	r.finishPending()
}

func (r *Runtime) finishPending() {
	if !r.pendingCfg {
		return
	}
	r.pendingCfg = false
	r.reconcile()
}

func (r *Runtime) reportError(err error) {
	r.allowed.Store(true)
	r.ctrl.SetRuntimeState(controller.PhaseError, "", err.Error())
}
