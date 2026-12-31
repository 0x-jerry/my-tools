package tinytranslate

import (
	"strings"
	"testing"
)

func TestCatalogIsComplete(t *testing.T) {
	cat, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	if len(cat.Languages) != 2 {
		t.Fatalf("languages = %d", len(cat.Languages))
	}
	spec := cat.Spec()
	if spec.ID != "tinytranslate" || len(spec.Languages) != 2 {
		t.Fatalf("spec = %+v", spec)
	}
	seen := map[string]bool{}
	for _, lang := range cat.Languages {
		if lang.Name == "" || seen[lang.Code] {
			t.Fatalf("bad language %+v", lang)
		}
		seen[lang.Code] = true
		if !strings.Contains(lang.Lang.URL, "/models/"+lang.Code+".ttpack.gz") {
			t.Fatalf("bad url %s", lang.Lang.URL)
		}
	}
	if !cat.supports("en", "zh") || !cat.supports("zh", "en") || cat.supports("en", "en") || cat.supports("en", "fr") || cat.supports("xx", "zh") {
		t.Fatal("supports mismatch")
	}
}
