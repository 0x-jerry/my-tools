# My Tools

用 Go 和 [MyGo](https://github.com/egoist/mygo) 原生 UI 写成的桌面工具集。目前内置第一个工具「生词本」：只需输入英文单词或生僻汉字，应用会通过可切换的字典来源查询读音、发音链接、释义和例句；确认后把结果快照保存到本机 SQLite。

界面全部使用 MyGo 原生控件，没有 Web 前端、Bun 或 TypeScript 构建步骤。SQLite 使用纯 Go 的 `modernc.org/sqlite`，默认以 `CGO_ENABLED=0` 构建。

## 环境与运行

需要 Go 1.27 或更新版本（本项目用 Go 1.27.4 开发）。MyGo 已作为 `go.mod` 的 `tool` 依赖固定在 `v1.0.0-beta.16`，首次运行会下载依赖。

```sh
# 检查环境
go tool mygo doctor

# 运行开发版
go tool mygo dev

# 运行全部测试（不访问真实字典网站）
go test ./...

# 交叉检查 cgo 依赖
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go build ./...

# 静态检查
go vet ./...

# 构建当前平台产物（输出目录由 mygo.json 的 out 指定为 build）
go tool mygo build
```

如果网络需要代理，请自行设置 `GOPROXY`。`mygo build` 的详细参数可用 `go tool mygo build -h` 查看。

## 数据文件

- 数据库文件位于 MyGo 的用户数据目录下的 `my-tools.db`（由 `mygo.App.Path(mygo.PathUserData)` 解析，具体位置随系统而变）。
- 应用只会在第一次进入某个工具页面时打开数据库、执行该工具的迁移并创建文件；停留在首页或侧栏不会创建 `my-tools.db`。
- 数据库只有一个连接（`SetMaxOpenConns(1)`），启用外键、WAL、`busy_timeout` 和 `synchronous=NORMAL`。
- 生词本保存的是确认时的快照：词条、读音、音频地址、释义、例句、来源适配器以及查询/创建/更新时间；之后重新查询不会自动改写已保存的词条，必须点「更新」确认。
- 搜索是 SQLite 的 `LIKE` 子串匹配（已转义 `%` 和 `_`），随意输入英文大小写、汉字、读音或释义即可过滤。

## 目录分工

```text
main.go                         组装注册表、懒数据库、窗口和生命周期
mygo.json                       应用名称、标识、版本与构建输出
internal/data/                  数据库连接与迁移加载器
internal/data/migrations/       所有迁移脚本（按 owner 分目录文件前缀）
internal/dictionary/            字典适配器接口、注册表、HTTP 请求与内置实现
internal/audio/                 音频下载、解码与播放，以及 Windows 语音朗读
internal/tool/                  工具定义、Registry、Controller 接口与 Env
internal/tools/                 具体工具的非 UI 逻辑
internal/tools/all.go           内置工具清单
internal/tools/vocab/           生词本的模型、SQLite 存储和状态控制器
internal/components/            唯一写样式、主题和可复用控件的地方（按组件分子包）
internal/shell/                 窗口壳、路由、页面切换、确认框与侧栏
internal/shell/views/<tool>/    各工具页面，只通过 components 搭界面
```

分层规则：

- `internal/components` 是唯一定义控件、样式和主题（LIGHT/DARK，跟随系统偏好）的地方。页面只能使用这里提供的组件，不直接导入 `github.com/egoist/mygo/style`，也不在页面里手写样式。
- UI 代码只允许放在 `internal/components` 和 `internal/shell`。`internal/tool`、`internal/data`、`internal/dictionary`、`internal/tools/*` 等非 UI 包不得导入 MyGo 的 UI/style 包，也不得导入 `components` 或 `shell`。
- `internal/shell` 只做页面组合、路由和事件转发，不写 SQL、HTTP 查询、迁移、校验或「能否保存」的判断。它不导入 `database/sql`、`net/http`、`internal/data`、`internal/dictionary`（测试除外）。
- 控制器是唯一能回答「当前预览能否保存」「这个操作会不会丢失未保存修改」的地方。控制器不依赖 MyGo；异步查询完成后由界面层通过 `Context.Post` 切回主线程更新页面信号，并在 `ui.OnCleanup` 中解除回调。
- 以上边界由 `internal/shell/architecture_test.go` 扫描 import 强制检查（检查生产源码，测试文件可为了内存数据库和假适配器导入相关包）。

## 迁移约定

所有迁移脚本放在 `internal/data/migrations/`，文件名为 `<owner>_<四位版本号>_<说明>.sql`，例如 `vocab_0001_create_entries.sql`。`go:embed` 加载后按 owner 分组。

- 每个文件只放一条 SQL 语句，加载器不拆分多条语句。
- 版本号从 `0001` 开始连续递增；已发布的脚本不要修改内容，也不要复用版本号。
- 每个版本在独立事务中执行，失败会连同版本记录一起回滚；只支持向前迁移，没有自动降级或备份。
- `internal/tools/vocab/vocab.go` 在打开工具时调用 `data.Migrate(ctx, db, "vocab")`，owner 与文件名前缀一致。

## 新增一个工具

以工具 ID `foo` 为例，目前所有工具都编译进同一个二进制，不支持外部工具热加载或插件扫描；新增工具后需要重新构建应用。

1. 在 `internal/tools/foo/` 写非 UI 逻辑：数据模型、存储和控制器。控制器实现 `tool.Controller` 的 `Dirty() bool`，并在状态变化后通知观察者。
2. 定义 `tool.Definition`：提供唯一且符合 `[a-z0-9][a-z0-9-]*` 的 `ID`、`Name`、`Summary`、`Tags` 和 `Open`。`Open` 里通过 `env.DB(env.Ctx)` 取数据库、调用 `data.Migrate(ctx, db, "foo")`、创建存储与控制器并返回。需要的任何状态校验都留在控制器里。
3. 在 `internal/data/migrations/` 新增 `foo_0001_*.sql` 等迁移。
4. 在 `internal/tools/all.go` 的 `All()` 中显式加入该工具的 `Definition`，决定它在侧栏和首页的顺序。首页和侧栏只读取元数据，不会调用 `Open`。
5. 在 `internal/shell/views/foo/` 写页面文件（按页面/区域拆分，例如 `page.go`、`list.go`），只使用 `internal/components` 的控件和布局；构建函数接收控制器、确认函数和音频服务，返回 `func()` 视图。页面通过控制器的方法改变状态，不自己查库或发网络请求。
6. 在 `internal/shell/view.go` 的 `pageBuilders` 表登记工具 ID 到页面构建函数（必要时做控制器类型断言）。没有登记视图的工具会显示「工具没有界面」；`Open` 失败会显示错误页和「重试」。
7. 在 `main.go` 的 `newToolRegistry()` / `newDictionaryRegistry()` 之外通常无需改动；如果工具需要新的共享依赖，在 `tool.Env` 和组装处补充，并保持 `Open` 的懒加载。
8. 补测试：控制器用内存 SQLite 做单元测试；页面用 `ui.NewTester` 和真实控制器做接线测试。确认首页到工具页的首次打开、失败重试、未保存修改确认和退出清理仍然正常。

## 字典适配器

`internal/dictionary` 定义 `Adapter` 接口：`ID()`、`Name()`、`Supports(term)`、`Lookup(ctx, term)`。内置三个来源，在 `main.go` 的 `newDictionaryRegistry()` 中按顺序注册：

- `freedict-en`：通过 `dictionaryapi.dev` 查询英文单词。
- `wiktionary-zh`：显示名「在线新华字典」，通过 `zd.hwxnet.com` 搜索并解析汉字释义；ID 保留旧值以兼容已保存词条的来源。
- `qianp-zh`：显示名「千篇国学字典」，通过 `zidian.qianp.com/zi/<汉字>` 查询汉字释义，并在遇到站点防爬校验时自动重试。

默认适配器由 `DefaultFor(term)` 选择第一个声明支持的来源，否则回退到第一个注册的适配器；用户可以在词条页面手动切换，也可以保存后再编辑词条的来源。新增适配器的步骤：

1. 在 `internal/dictionary/` 实现 `Adapter`，返回稳定的 ID（同样符合 `[a-z0-9][a-z0-9-]*`）和显示名称。查询失败时区分「未收录」`dictionary.ErrNotFound` 与其他错误，并清理空白、去重、限制过长的结果（可参考现有适配器）。
2. 在 `main.go` 的 `newDictionaryRegistry()` 中注册；顺序决定默认选择。
3. 用固定响应或 `httptest.Server` 写测试，不让测试访问真实网站。

注意：

- 查询会把用户输入的词条发送到对应第三方网站，请留意隐私和网络环境。
- 内置来源都是公开服务，可能限流、变更页面结构、停服或被网络拦截；某个来源失败时表单内容会保留，可以切换来源或重试，但失败结果不能保存。
- 首版不做查询缓存，也不保证离线可用。
- 只保存音频地址（协议相对地址会补全为 `https:`）；有远程音频时优先下载解码播放，缺少音频或播放失败时自动回退到系统语音：汉字使用 `speech://zh-CN/<汉字>`，其他词条使用 `speech://en-US/<词条>`，通过 Windows SAPI 朗读。系统需要安装对应语言的语音（中文如 Microsoft Huihui）。回退也失败时会显示错误但不阻塞保存。

## 当前限制

- 不支持外部工具或外部脚本的热加载，工具必须在编译前注册并实现控制器与页面。
- 搜索只做子串匹配，没有拼音、分词、错字纠正或繁简转换。
- 未保存的草稿只保存在内存中，应用崩溃或被强制结束时可能丢失；只有切换词条、新增、离开工具和正常关闭窗口时会询问。
