package tools

import (
	"my-tools/internal/tool"
	"my-tools/tools/asr"
	inputvisualizer "my-tools/tools/input-visualizer"
	"my-tools/tools/llm"
	screenrecorder "my-tools/tools/screen-recorder"
	selectiontoolbar "my-tools/tools/selection-toolbar"
	"my-tools/tools/translate"
	"my-tools/tools/tts"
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
		inputvisualizer.Tool(),
		translate.Tool(),
		tts.Tool(),
		screenrecorder.Tool(),
	}
}
