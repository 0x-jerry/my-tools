package controller

import (
	"testing"

	"my-tools/tools/vocab/dictionary"
)

func TestControllerConfigureFiltersAdapters(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	c.Configure([]string{zh.ID()}, dictionary.LanguageChinese, defaultPageSize)
	st := c.State()
	if len(st.Adapters) != 1 || st.Adapters[0].ID != zh.ID() || st.AdapterID != zh.ID() {
		t.Fatalf("state after configure = %#v", st)
	}
	c.SetTerm("龘")
	st = waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if st.PreviewAdapterID != zh.ID() || st.Preview.Definitions[0].Meaning != "wiktionary-zh meaning of 龘" {
		t.Fatalf("lookup after configure = %#v", st)
	}
	c.Configure(nil, "", defaultPageSize)
	c.NewDraft()
	st = c.State()
	if len(st.Adapters) != 2 {
		t.Fatalf("adapters after reset = %#v", st.Adapters)
	}
}

func TestControllerAdapterOptionsMatchTermLanguage(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	if len(c.State().Adapters) != 2 {
		t.Fatalf("initial adapters = %#v", c.State().Adapters)
	}

	c.SetTerm("apple")
	st := waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	if st.AdapterID != en.ID() || len(st.Adapters) != 1 || st.Adapters[0].ID != en.ID() {
		t.Fatalf("en term adapters = %#v adapter=%q", st.Adapters, st.AdapterID)
	}
	c.SetAdapter(zh.ID())
	st = c.State()
	if st.AdapterID != en.ID() || zh.calls.Load() != 0 {
		t.Fatalf("mismatched source selected: %#v calls=%d", st, zh.calls.Load())
	}

	c.SetAdapter(en.ID())
	c.SetTerm("龘")
	st = waitState(t, c, func(s State) bool {
		return s.PreviewStatus == PreviewSuccess && s.Preview.Term == "龘"
	})
	if st.AdapterID != zh.ID() || st.PreviewAdapterID != zh.ID() ||
		len(st.Adapters) != 1 || st.Adapters[0].ID != zh.ID() {
		t.Fatalf("zh term adapters = %#v adapter=%q", st.Adapters, st.AdapterID)
	}
	enCalls := en.calls.Load()
	c.SetAdapter(en.ID())
	st = c.State()
	if st.AdapterID != zh.ID() || en.calls.Load() != enCalls {
		t.Fatalf("mismatched source selected: %#v calls=%d", st, en.calls.Load())
	}

	c.NewDraft()
	if got := len(c.State().Adapters); got != 2 {
		t.Fatalf("empty term adapters = %d", got)
	}
}
func TestControllerOnlyQueriesEnabledDictionaries(t *testing.T) {
	en, zh := makeAdapters()
	env := newTestEnv(t, en, zh)
	c := env.ctrl
	c.Configure([]string{en.ID()}, dictionary.LanguageEnglish, defaultPageSize)
	c.SetTerm("apple")
	waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewSuccess })
	enCalls := en.calls.Load()

	c.SetAdapter(zh.ID())
	st := c.State()
	if st.AdapterID != en.ID() || st.PreviewAdapterID != en.ID() || zh.calls.Load() != 0 {
		t.Fatalf("disabled adapter queried: state=%#v zhCalls=%d", st, zh.calls.Load())
	}

	c.Configure([]string{}, "", defaultPageSize)
	st = waitState(t, c, func(s State) bool { return s.PreviewStatus == PreviewError })
	if st.PreviewError != "没有启用的词典，请先在设置中启用词典" {
		t.Fatalf("no adapter error = %q", st.PreviewError)
	}
	if en.calls.Load() != enCalls || zh.calls.Load() != 0 {
		t.Fatalf("queries with no enabled dictionaries: en=%d zh=%d", en.calls.Load(), zh.calls.Load())
	}
}
