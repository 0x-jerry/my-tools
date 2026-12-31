package tinytranslate

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestInstallAndTranslateIntegration(t *testing.T) {
	if os.Getenv("TRANSLATE_TEST_INSTALL") == "" {
		t.Skip("set TRANSLATE_TEST_INSTALL=1 to download the real models")
	}
	factory := NewFactory()
	ad, err := factory.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	plan, err := ad.Plan("en", "zh")
	if err != nil || len(plan.Missing) == 0 {
		t.Fatalf("plan: %v, %d", err, len(plan.Missing))
	}
	if err := ad.Install(context.Background(), "en", "zh", nil); err != nil {
		t.Fatal(err)
	}
	plan, err = ad.Plan("en", "zh")
	if err != nil || len(plan.Missing) != 0 {
		t.Fatalf("after install: %v, %+v", err, plan.Missing)
	}
	eng, err := ad.NewEngine("en", "zh")
	if err != nil {
		t.Fatal(err)
	}
	got, err := eng.Translate(context.Background(), "Hello")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("translation: %q", got)
	if strings.TrimSpace(got) == "" {
		t.Fatal("empty translation")
	}
	if err := eng.Close(); err != nil {
		t.Fatal(err)
	}
}
