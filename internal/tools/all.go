package tools

import (
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab/views"
)

// All lists the tools that are compiled into the application, in sidebar
// order.
func All() []tool.Definition {
	return []tool.Definition{
		views.Tool(),
	}
}
