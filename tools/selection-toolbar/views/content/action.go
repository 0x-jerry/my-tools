package content

import (
	"my-tools/internal/tool"
	"my-tools/tools/selection-toolbar/controller"
)

type previewItem struct {
	controller.Item
	Info tool.ActionInfo
}

func actionOptions(catalog tool.ActionCatalog) []tool.ActionInfo {
	if catalog == nil {
		return nil
	}
	return catalog.Actions()
}

func findAction(catalog tool.ActionCatalog, id string) (tool.ActionInfo, bool) {
	for _, info := range actionOptions(catalog) {
		if info.ID == id {
			return info, true
		}
	}
	return tool.ActionInfo{}, false
}

func actionName(info tool.ActionInfo) string {
	if info.Name == nil {
		return ""
	}
	return info.Name()
}

func actionDescription(info tool.ActionInfo) string {
	if info.Description == nil {
		return ""
	}
	return info.Description()
}

func buttonLabel(info tool.ActionInfo, label string) string {
	if label != "" {
		return label
	}
	return actionName(info)
}
