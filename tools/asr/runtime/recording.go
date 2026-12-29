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
	detectMinSamples = 16000
)

func (r *Runtime) appendAudio(chunk []int16) []int16 {
	remaining := maxRecordSamples - len(r.buffer)
	if remaining <= 0 {
		return nil
	}
	if len(chunk) > remaining {
		chunk = chunk[:remaining]
	}
	r.buffer = append(r.buffer, chunk...)
	return chunk
}

func (r *Runtime) handleChunk(chunk []int16) error {
	accepted := r.appendAudio(chunk)
	if len(accepted) == 0 {
		return nil
	}
	if r.session != nil {
		return r.pushSession(accepted)
	}
	if r.recording && r.lidReady {
		return r.detectDuringRecording()
	}
	return nil
}

func (r *Runtime) pushSession(samples []int16) error {
	for off := 0; off < len(samples); off += pushChunkSamples {
		end := min(off+pushChunkSamples, len(samples))
		if err := r.session.Push(samples[off:end]); err != nil {
			return err
		}
	}
	r.updatePartial()
	return nil
}

func (r *Runtime) ensureSession() error {
	if r.session != nil {
		return nil
	}
	s, err := r.engine.Start()
	if err != nil {
		return err
	}
	r.session = s
	r.partial = ""
	if err := r.pushSession(r.buffer); err != nil {
		r.session = nil
		_ = s.Close()
		return err
	}
	return nil
}

func (r *Runtime) updatePartial() {
	if r.session == nil {
		return
	}
	text := strings.TrimSpace(r.session.LiveText())
	if text == r.partial {
		return
	}
	r.partial = text
	r.ctrl.SetPartialText(text)
}

func (r *Runtime) clearPartial() {
	r.partial = ""
	r.ctrl.SetPartialText("")
}

func (r *Runtime) detectDuringRecording() error {
	if len(r.buffer) < r.nextDetect {
		return nil
	}
	chosen, ok, err := r.detectLanguage()
	if err != nil {
		return err
	}
	if !ok {
		r.nextDetect = len(r.buffer) + detectMinSamples
		return nil
	}
	r.engine.UnloadLanguageID()
	r.lidReady = false
	if err := r.loadModel(chosen); err != nil {
		return err
	}
	r.loadedLang = chosen
	return r.ensureSession()
}

func (r *Runtime) startRecording(target uintptr) {
	if !r.allowed.Load() || r.recording || r.stopping.Load() {
		return
	}
	r.cancelIdle()
	lang, plan, err := r.recordingPlan()
	if err != nil {
		r.releaseEngine()
		r.reportError(err)
		return
	}
	if plan.lid {
		plan.lidReady = r.lidReady
		plan.loadedLang = r.loadedLang
	} else {
		plan.modelReady = r.loadedLang == plan.model
	}
	stream, err := r.capture.Start()
	if err != nil {
		r.releaseEngine()
		r.reportError(err)
		return
	}
	r.allowed.Store(false)
	r.stream = stream
	r.chunks = stream.Chunks()
	r.target = target
	r.recordLang = lang
	r.buffer = nil
	r.nextDetect = detectMinSamples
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
	r.clearPartial()
	r.ctrl.SetRuntimeState(controller.PhaseLoading, "", "")
	r.startPrep(plan)
}

func (r *Runtime) stopTimer() {
	if r.timerStop != nil {
		r.timerStop()
		r.timerStop = nil
	}
}

func (r *Runtime) closeStream() {
	if r.stream == nil {
		return
	}
	stream := r.stream
	r.stream = nil
	r.chunks = nil
	stream.Stop()
	for range stream.Chunks() {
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
	stream := r.stream
	r.stream = nil
	stream.Stop()
	var pushErr error
	for chunk := range stream.Chunks() {
		if pushErr != nil {
			continue
		}
		if err := r.handleChunk(chunk); err != nil {
			pushErr = err
		}
	}
	prep := r.waitPrep()
	if err := stream.Err(); err != nil {
		r.failRecording(err)
		return
	}
	if pushErr != nil {
		r.failRecording(pushErr)
		return
	}
	if prep.err != nil {
		r.failRecording(prep.err)
		return
	}
	r.ctrl.SetRuntimeState(controller.PhaseTranscribing, "", "")
	if r.session == nil {
		ready, err := r.startDeferredSession()
		if err != nil {
			r.failRecording(err)
			return
		}
		if !ready {
			return
		}
	}
	session := r.session
	r.session = nil
	text, err := session.Finish()
	_ = session.Close()
	if err != nil {
		r.failRecording(err)
		return
	}
	r.clearPartial()
	text = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(text), "..."))
	if r.stopping.Load() {
		return
	}
	if text != "" {
		r.ctrl.SetLastText(text)
	}
	if text == "" {
		r.finishUtterance()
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
	r.finishUtterance()
	if injectErr != nil {
		r.ctrl.SetRuntimeState(controller.PhaseError, "", injectErr.Error())
	} else {
		r.ctrl.SetRuntimeState(controller.PhaseReady, notice, "")
	}
	r.allowed.Store(true)
	r.finishPending()
}

func (r *Runtime) startDeferredSession() (bool, error) {
	if r.recordLang == controller.LanguageAuto {
		chosen, ok, err := r.detectLanguage()
		if err != nil {
			return false, err
		}
		if !ok {
			r.clearPartial()
			r.finishUtterance()
			r.ctrl.SetRuntimeState(controller.PhaseReady, "", "")
			r.allowed.Store(true)
			r.finishPending()
			return false, nil
		}
		if r.lidReady {
			r.engine.UnloadLanguageID()
			r.lidReady = false
		}
		if r.loadedLang != chosen {
			if err := r.loadModel(chosen); err != nil {
				return false, err
			}
			r.loadedLang = chosen
		}
	} else if r.loadedLang != r.recordLang {
		if err := r.loadModel(r.recordLang); err != nil {
			return false, err
		}
		r.loadedLang = r.recordLang
	}
	if err := r.ensureSession(); err != nil {
		return false, err
	}
	return true, nil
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

func (r *Runtime) finishUtterance() {
	if r.session != nil {
		_ = r.session.Close()
		r.session = nil
	}
	r.buffer = nil
	r.prepErr = nil
	r.nextDetect = 0
	r.scheduleIdle()
}

func (r *Runtime) failRecording(err error) {
	r.recording = false
	r.stopTimer()
	r.closeStream()
	r.buffer = nil
	r.clearPartial()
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
