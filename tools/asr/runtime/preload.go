package runtime

import (
	"my-tools/tools/asr/adapter"
	"my-tools/tools/asr/controller"
)

type prepPlan struct {
	model      string
	lid        bool
	modelReady bool
	lidReady   bool
	loadedLang string
}

type prepResult struct {
	lang string
	lid  bool
	err  error
}

func (r *Runtime) recordingPlan() (string, prepPlan, error) {
	settings := r.ctrl.Settings()
	lang := settings.Language
	if lang != controller.LanguageAuto {
		if !r.ctrl.EngineInstalled() || !r.ctrl.ModelInstalled(lang) {
			return "", prepPlan{}, adapter.ErrIncomplete
		}
		return lang, prepPlan{model: lang}, nil
	}
	installed := r.ctrl.InstalledModels()
	if len(installed) == 0 {
		return "", prepPlan{}, adapter.ErrIncomplete
	}
	if len(installed) == 1 {
		return lang, prepPlan{model: installed[0]}, nil
	}
	if !r.ctrl.EngineInstalled() {
		return "", prepPlan{}, adapter.ErrIncomplete
	}
	if !r.ctrl.Spec().SupportsLanguageID {
		return "", prepPlan{}, adapter.ErrLanguageIDUnsupported
	}
	return lang, prepPlan{lid: true}, nil
}

func (r *Runtime) startPrep(plan prepPlan) {
	ch := make(chan prepResult, 1)
	r.prepCh = ch
	r.prepErr = nil
	go func() {
		ch <- r.prepareEngine(plan)
	}()
}

func (r *Runtime) prepareEngine(plan prepPlan) prepResult {
	if plan.lid {
		if !plan.lidReady {
			if err := r.engine.LoadLanguageID(); err != nil {
				return prepResult{err: err}
			}
		}
		return prepResult{lang: plan.loadedLang, lid: true}
	}
	if !plan.modelReady {
		if err := r.loadModel(plan.model); err != nil {
			return prepResult{err: err}
		}
	}
	return prepResult{lang: plan.model}
}

func (r *Runtime) applyPrep(res prepResult) {
	r.prepCh = nil
	r.prepErr = res.err
	if res.err != nil {
		return
	}
	r.loadedLang = res.lang
	r.lidReady = res.lid
	if !r.recording {
		return
	}
	if !res.lid {
		if err := r.ensureSession(); err != nil {
			r.failRecording(err)
			return
		}
	}
	r.ctrl.SetRuntimeState(controller.PhaseRecording, "", "")
}

func (r *Runtime) waitPrep() prepResult {
	if r.prepCh != nil {
		r.applyPrep(<-r.prepCh)
	}
	return prepResult{lang: r.loadedLang, lid: r.lidReady, err: r.prepErr}
}
