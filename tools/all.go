package tools

import (
	"my-tools/internal/tool"
	selectiontoolbar "my-tools/tools/selection-toolbar"
	"my-tools/tools/vocab"
)

// All lists the tools that are compiled into the application, in sidebar
// order.
func All() []tool.Definition {
	return []tool.Definition{
		vocab.Tool(),
		selectiontoolbar.Tool(),
	}
}
