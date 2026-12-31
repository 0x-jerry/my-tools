package controller

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestSettingsDefaultsAndNormalize(t *testing.T) {
	model := SettingsModel{}
	var defaults Settings
	if err := json.Unmarshal(model.Defaults(), &defaults); err != nil {
		t.Fatal(err)
	}
	if defaults.TargetLanguage != TargetLanguageSystem ||
		len(defaults.Dictionaries) != 2 ||
		defaults.Dictionaries[0] != DictionaryCambridge ||
		defaults.Dictionaries[1] != DictionaryHwxnet ||
		defaults.PageSize != defaultPageSize {
		t.Fatalf("defaults = %+v", defaults)
	}

	normalized, err := model.Normalize(json.RawMessage(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	var got Settings
	if err := json.Unmarshal(normalized, &got); err != nil {
		t.Fatal(err)
	}
	if got.TargetLanguage != TargetLanguageSystem || len(got.Dictionaries) != 2 || got.PageSize != defaultPageSize {
		t.Fatalf("normalized empty = %+v", got)
	}

	normalized, err = model.Normalize(json.RawMessage(`{"targetLanguage":"zh-Hans","dictionaries":["wiktionary-zh","wiktionary-zh"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(normalized, &got); err != nil {
		t.Fatal(err)
	}
	if got.TargetLanguage != TargetLanguageChinese || len(got.Dictionaries) != 1 || got.Dictionaries[0] != DictionaryHwxnet {
		t.Fatalf("normalized custom = %+v", got)
	}

	normalized, err = model.Normalize(json.RawMessage(`{"dictionaries":[]}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(normalized, &got); err != nil {
		t.Fatal(err)
	}
	if got.TargetLanguage != TargetLanguageSystem || len(got.Dictionaries) != 0 {
		t.Fatalf("normalized empty dictionaries = %+v", got)
	}

	normalized, err = model.Normalize(json.RawMessage(`{"pageSize":50}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(normalized, &got); err != nil {
		t.Fatal(err)
	}
	if got.PageSize != 50 {
		t.Fatalf("normalized page size = %+v", got)
	}
}

func TestSettingsNormalizeRejectsInvalidValues(t *testing.T) {
	model := SettingsModel{}
	if _, err := model.Normalize(json.RawMessage(`{"targetLanguage":"fr"}`)); !errors.Is(err, ErrInvalidTargetLanguage) {
		t.Fatalf("invalid target language error = %v", err)
	}
	if _, err := model.Normalize(json.RawMessage(`{"dictionaries":["unknown"]}`)); !errors.Is(err, ErrInvalidDictionaries) {
		t.Fatalf("invalid dictionaries error = %v", err)
	}
	if _, err := model.Normalize(json.RawMessage(`{"pageSize":15}`)); !errors.Is(err, ErrInvalidPageSize) {
		t.Fatalf("invalid page size error = %v", err)
	}
	if _, err := model.Normalize(json.RawMessage(`not-json`)); err == nil {
		t.Fatal("malformed settings accepted")
	}
}
