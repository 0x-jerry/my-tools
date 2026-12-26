package vocab

import (
	"my-tools/internal/data"
	"my-tools/internal/tool"
)

// Tool is the vocab tool definition registered by internal/tools.
var Tool = tool.Definition{
	ID:      "vocab",
	Name:    "生词本",
	Summary: "输入单词或生僻字，查询读音、释义和例句并保存到本机。",
	Open: func(env tool.Env) (tool.Controller, error) {
		db, err := env.DB(env.Ctx)
		if err != nil {
			return nil, err
		}
		if err := data.Migrate(env.Ctx, db, "vocab"); err != nil {
			return nil, err
		}
		store := NewStore(db)
		return NewController(env.Ctx, store, env.Dictionary)
	},
}
