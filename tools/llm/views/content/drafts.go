package content

import (
	"fmt"

	"my-tools/internal/components"
	"my-tools/tools/llm/controller"
)

func (st *state) syncPromptDraft(snap controller.Snapshot) {
	d := snap.PromptDraft
	key := "none"
	if d != nil {
		key = fmt.Sprintf("%d", d.ID)
	}
	if key != st.prompts.draftKey {
		st.prompts.draftKey = key
		if d == nil {
			components.SetSignal(st.prompts.draftOn, false)
			components.SetSignal(st.prompts.draftID, 0)
		} else {
			components.SetSignal(st.prompts.draftOn, true)
			components.SetSignal(st.prompts.draftID, d.ID)
			st.prompts.name.Set(d.Name)
			st.prompts.instruction.Set(d.Instruction)
			st.prompts.provider.Set(fmt.Sprintf("%d", d.ProviderID))
			st.prompts.model.Set(d.ModelOverride)
			st.prompts.thinking.Set(d.ThinkingLevel)
		}
	}
	components.SetSignal(st.prompts.err, snap.PromptError)
}

func (st *state) syncProviderDraft(snap controller.Snapshot) {
	d := snap.ProviderDraft
	key := "none"
	if d != nil {
		key = fmt.Sprintf("%d", d.ID)
	}
	if key != st.providers.draftKey {
		st.providers.draftKey = key
		if d == nil {
			components.SetSignal(st.providers.draftOn, false)
			components.SetSignal(st.providers.draftID, 0)
		} else {
			components.SetSignal(st.providers.draftOn, true)
			components.SetSignal(st.providers.draftID, d.ID)
			st.providers.name.Set(d.Name)
			st.providers.base.Set(d.BaseURL)
			st.providers.key.Set(d.APIKey)
			st.providers.model.Set(d.Model)
			st.providers.thinking.Set(d.ThinkingLevel)
		}
	}
	components.SetSignal(st.providers.err, snap.ProviderError)
}
