# My Tools UI 原型

用 Vite + Vue 3 + TypeScript + vue-router 搭的纯前端界面原型，对应 Windows 11 Fluent / Mica 风格，仅面向桌面端。页面里的词条、释义和例句都是 `src/data` 下的静态示例，不连接 SQLite，也不调用字典接口；真正可用的桌面应用是仓库根目录的 Go + MyGo 原生 UI。

## 技术栈

- Bun 1.5 管理依赖与运行脚本
- Vue 3.5 + vue-router 5 + Vite 8
- TypeScript 通过 `typescript-native-bridge` 覆盖：类型检查仍走 TypeScript 6 的 API（因此 `vue-tsc` 可用），检查器换成 Go 写的 TypeScript 7（tsgo）
- 无额外 UI 组件库，样式沿用原型里的 CSS 变量与类

`package.json` 中 `devDependencies.typescript` 指向 `npm:typescript-native-bridge@6.0.3-tsgo.7.1.2.bridge.2`，并用 `overrides` 把依赖树里的 `typescript` 一并替换。执行类型检查时会看到：

```text
▎ TNB ACTIVE — `typescript` is the tsgo-backed fork
```

升级时请保持 `devDependencies` 和 `overrides` 里的版本一致，避免装进两份不同版本的桥接包。

## 目录结构

```text
ui/
  index.html                Vite 入口
  public/icon.svg           应用图标（黑白工具箱）
  src/
    main.ts                 挂载应用、引入全局样式
    App.vue                 窗口外壳（标题栏 + 侧栏 + 主内容区）
    router/index.ts         路由：/ 首页、/vocab 生词本
    components/
      AppTitlebar.vue       标题栏与窗口按钮
      AppSidebar.vue        侧栏搜索、导航、设置/关于
      DatePicker.vue        自定义日期选择器（支持有数据日期打点）
      CustomSelect.vue      自定义下拉选择组件
      ToolCard.vue          首页工具卡片
      VocabEditorCard.vue   词条编辑/新增右侧卡片
      WordPreview.vue       词条预览面板
    views/
      HomeView.vue          首页工具网格
      VocabView.vue         生词本列表、筛选、编辑表单与预览
    data/
      tools.ts              工具卡片示例数据
      vocab.ts              词条与预览示例数据
    utils/
      date.ts               日期格式化与解析
    styles/                 按 tokens / window / sidebar / controls / cards / pages / vocab / date-picker 拆分的样式
```

## 开发与构建

需要 Bun 1.5；类型检查依赖 Node.js 20.19+。`typescript-native-bridge` 支持 Windows、macOS 和 glibc Linux，不支持 Alpine/musl。

```bash
cd ui
bun install
bun run dev        # 本地开发，默认 http://localhost:5173
bun run typecheck  # vue-tsc --noEmit，走 TNB 检查
bun run build      # 类型检查后构建到 dist/
bun run preview    # 预览构建产物
```

## 与 Go 版的关系

这个目录只作为视觉与布局参考。Go 版仍使用 MyGo 原生组件，`internal/components` 是唯一样式来源；两边改动需要各自同步。路由目前只有：

- `/`：首页工具卡片
- `/vocab`：生词本界面

新增工具页时，在 `src/views` 加页面、`src/router/index.ts` 注册路由，并把入口数据加到 `src/data/tools.ts` 即可。
