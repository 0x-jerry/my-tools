package tools

import (
	"my-tools/internal/tool"
	"my-tools/tools/asr"
	"my-tools/tools/llm"
	selectiontoolbar "my-tools/tools/selection-toolbar"
	"my-tools/tools/vocab"
)

// All lists the tools that are compiled into the application, in sidebar
// order.
func All() []tool.Definition {
	return []tool.Definition{
		vocab.Tool(),
		llm.Tool(),
		asr.Tool(),
		selectiontoolbar.Tool(),
	}
}
