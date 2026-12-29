package runtime

import "sync"

type fakeSession struct {
	mu       sync.Mutex
	pushed   int
	pushErr  error
	live     string
	finish   string
	finErr   error
	finishes int
	closed   bool
}

func (s *fakeSession) Push(samples []int16) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pushErr != nil {
		return s.pushErr
	}
	s.pushed += len(samples)
	return nil
}
func (s *fakeSession) LiveText() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.live
}
func (s *fakeSession) Finish() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.finishes++
	if s.finErr != nil {
		return "", s.finErr
	}
	return s.finish, nil
}
func (s *fakeSession) Close() error {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	return nil
}

type fakeEngine struct {
	mu           sync.Mutex
	loadErr      error
	lidErr       error
	startErr     error
	finishText   string
	liveText     string
	pushErr      error
	finishErr    error
	detectResult string
	detectErr    error
	detectEmpty  bool
	loads        []string
	modelPaths   []string
	vadPaths     []string
	lidPaths     []string
	lidLoads     int
	lidUnloads   int
	detections   [][]string
	closed       int
	sessions     []*fakeSession
}

func (e *fakeEngine) Load(modelPath, vadPath, lang string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.loadErr != nil {
		return e.loadErr
	}
	e.loads = append(e.loads, lang)
	e.modelPaths = append(e.modelPaths, modelPath)
	e.vadPaths = append(e.vadPaths, vadPath)
	return nil
}
func (e *fakeEngine) LoadLanguageID(lidPath, vadPath string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.lidErr != nil {
		return e.lidErr
	}
	e.lidLoads++
	e.lidPaths = append(e.lidPaths, lidPath)
	e.vadPaths = append(e.vadPaths, vadPath)
	return nil
}
func (e *fakeEngine) UnloadLanguageID() {
	e.mu.Lock()
	e.lidUnloads++
	e.mu.Unlock()
}
func (e *fakeEngine) DetectLanguage(samples []int16, candidates []string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.detectErr != nil {
		return "", e.detectErr
	}
	e.detections = append(e.detections, append([]string(nil), candidates...))
	if e.detectEmpty {
		return "", nil
	}
	if e.detectResult != "" {
		return e.detectResult, nil
	}
	if len(candidates) > 0 {
		return candidates[0], nil
	}
	return "", nil
}
func (e *fakeEngine) Start() (Session, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.startErr != nil {
		return nil, e.startErr
	}
	s := &fakeSession{finish: e.finishText, live: e.liveText, pushErr: e.pushErr, finErr: e.finishErr}
	e.sessions = append(e.sessions, s)
	return s, nil
}
func (e *fakeEngine) Close() error {
	e.mu.Lock()
	e.closed++
	e.mu.Unlock()
	return nil
}
func (e *fakeEngine) loadCount() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.loads)
}
func (e *fakeEngine) lidLoadCount() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.lidLoads
}
func (e *fakeEngine) lidUnloadCount() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.lidUnloads
}
func (e *fakeEngine) closeCount() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.closed
}
func (e *fakeEngine) sessionCount() int {
	e.mu.Lock()
	defer e.mu.Unlock()
	return len(e.sessions)
}
func (e *fakeEngine) lastLang() string {
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.loads) == 0 {
		return ""
	}
	return e.loads[len(e.loads)-1]
}
func (e *fakeEngine) lastSession() *fakeSession {
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.sessions) == 0 {
		return nil
	}
	return e.sessions[len(e.sessions)-1]
}
