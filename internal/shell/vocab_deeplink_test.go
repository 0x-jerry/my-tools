package shell

import (
	"testing"

	"my-tools/internal/components"
	"my-tools/internal/tools/vocab/controller"
)

func TestOpenVocabDraftQueuesWhileConfirmOpen(t *testing.T) {
	h := newVocabHarness(t, &fakeAdapter{id: "fake-en", name: "Fake EN"})
	h.shell.confirm = h.shell.showConfirm
	h.shell.showConfirm(components.ConfirmRequest{Title: "已有确认"}, nil)
	h.tt.Frame()

	h.shell.OpenVocabDraft("first")
	h.shell.OpenVocabDraft("second")
	h.tt.Frame()
	if h.shell.router.Path() == "/tools/vocab" && h.ctrl.State().Term != "" {
		t.Fatalf("draft opened while confirm was open: %q", h.ctrl.State().Term)
	}

	h.shell.confirmOpen.Set(false)
	h.shell.OpenVocabDraft("third")
	h.tt.Frame()
	h.shell.confirmed()
	waitUI(t, h.tt, "queued term", func() bool {
		st := h.ctrl.State()
		return st.Term == "third" && st.PreviewStatus == controller.PreviewSuccess
	})
	if countEntries(t, h.db) != 0 {
		t.Fatalf("deep link wrote entries: %d", countEntries(t, h.db))
	}
}

func TestOpenVocabDraftWaitsForChainedConfirm(t *testing.T) {
	h := newVocabHarness(t, &fakeAdapter{id: "fake-en", name: "Fake EN"})
	h.shell.confirm = h.shell.showConfirm
	h.shell.showConfirm(components.ConfirmRequest{Title: "第一步"}, func() {
		h.shell.showConfirm(components.ConfirmRequest{Title: "第二步"}, nil)
	})
	h.tt.Frame()

	h.shell.OpenVocabDraft("queued")
	h.shell.confirmOpen.Set(false)
	h.shell.confirmed()
	h.tt.Frame()
	if !h.shell.confirmOpen.Get() {
		t.Fatal("second confirm did not open")
	}
	if st := h.ctrl.State(); st.Term == "queued" {
		t.Fatal("queued draft ran before the second confirm closed")
	}

	h.shell.confirmOpen.Set(false)
	h.tt.Frame()
	h.shell.confirmed()
	waitUI(t, h.tt, "queued term", func() bool {
		st := h.ctrl.State()
		return st.Term == "queued" && st.PreviewStatus == controller.PreviewSuccess
	})
}
