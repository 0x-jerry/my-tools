package vocab

import (
	"net/http"

	"my-tools/internal/data"
	"my-tools/internal/tool"
	"my-tools/internal/tools/vocab/dictionary"
)

// NewToolWithRegistry builds a vocab tool definition backed by registry.
func NewToolWithRegistry(registry *dictionary.Registry) tool.Definition {
	return newTool(func() (*dictionary.Registry, func(), error) {
		return registry, nil, nil
	})
}

// Tool is the vocab tool definition registered by internal/tools.
var Tool = newTool(func() (*dictionary.Registry, func(), error) {
	client := &http.Client{}
	registry, err := newDictionaryRegistry(client)
	if err != nil {
		return nil, nil, err
	}
	return registry, client.CloseIdleConnections, nil
})

func newTool(makeRegistry func() (*dictionary.Registry, func(), error)) tool.Definition {
	return tool.Definition{
		ID:      "vocab",
		Name:    "生词本",
		Summary: "输入单词或生僻字，查询读音、释义和例句，确认后保存到本机。",
		Tags:    []string{"读音", "释义", "例句", "多字典"},
		Open: func(env tool.Env) (tool.Controller, error) {
			db, err := env.DB(env.Ctx)
			if err != nil {
				return nil, err
			}
			if err := data.Migrate(env.Ctx, db, "vocab"); err != nil {
				return nil, err
			}
			registry, closeFn, err := makeRegistry()
			if err != nil {
				if closeFn != nil {
					closeFn()
				}
				return nil, err
			}
			ctrl, err := NewController(env.Ctx, NewStore(db), registry)
			if err != nil {
				if closeFn != nil {
					closeFn()
				}
				return nil, err
			}
			ctrl.close = closeFn
			return ctrl, nil
		},
	}
}
