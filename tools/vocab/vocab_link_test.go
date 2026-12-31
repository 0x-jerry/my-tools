package vocab

import (
	"net/url"
	"testing"

	"my-tools/internal/tool"
	"my-tools/tools/vocab/link"
)

func TestNativeLinkBuildsVocabURL(t *testing.T) {
	def := Tool()
	if def.NativeLink == nil {
		t.Fatal("native link handler missing")
	}
	raw, err := def.NativeLink([]byte(`{"action":"add","word":"apple"}`))
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if u.Scheme != "mytools" || u.Host != "tool" || u.Path != "/vocab" {
		t.Fatalf("link = %q", raw)
	}
	if word, ok := link.Parse(u.Query()); !ok || word != "apple" {
		t.Fatalf("link = %q", raw)
	}
}

func TestDeepLinkOpensVocabDraft(t *testing.T) {
	ctrl := newTestController(t)
	host := &testHost{}
	def := Tool()
	if def.DeepLink == nil {
		t.Fatal("deep link handler missing")
	}
	u, err := url.Parse(link.AddURL("apple"))
	if err != nil {
		t.Fatal(err)
	}
	def.DeepLink(tool.LinkRequest{Query: u.Query()}, host)
	if host.openID != "vocab" || host.openApply == nil {
		t.Fatalf("open = %q apply=%v", host.openID, host.openApply != nil)
	}
	host.openApply(ctrl)
	if ctrl.State().Term != "apple" {
		t.Fatalf("term = %q", ctrl.State().Term)
	}
}
