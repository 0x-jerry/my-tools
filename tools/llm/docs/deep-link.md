# LLM 聊天 Deep Link 协议

外部程序通过以下 URI 让 LLM 聊天使用指定提示词打开悬浮窗，并可选地传入一段文本：

```text
mytools://tool/llm?agent=<URL 编码后的 agent>&text=<URL 编码后的文本>
```

通用的 URI 校验、按工具 ID 分发和单实例转发规则见 [Deep Link 协议](../../../docs/deep-link.md)。

## LLM 聊天规则

Shell 按工具 ID `llm` 把请求分发到 LLM 聊天。query 支持以下参数：

| 参数 | 要求 |
| --- | --- |
| `agent` | 必填；解析后去掉首尾空白并转为小写，必须匹配 `^[a-z0-9][a-z0-9-]{0,63}$`，并且对应一个已保存的提示词 |
| `text` | 可选；缺失时按空字符串处理，保留原有空白、换行和 Unicode 字符 |

- `agent` 和 `text` 使用 UTF-8 文本并进行 URL 查询参数编码。空格可以编码为 `+` 或 `%20`。
- 除 `agent` 和 `text` 外的查询参数会被忽略。
- `agent` 查找不区分大小写，但仍需符合上述格式。
- `agent` 缺失、格式无效或找不到对应提示词时，请求不会创建会话，也不会自动发送任何内容。

## 示例

```text
mytools://tool/llm?agent=explain&text=hello%20world
mytools://tool/llm?agent=explain&text=%E4%BD%A0%E5%A5%BD
mytools://tool/llm?agent=explain&text=first%0Asecond
mytools://tool/llm?agent=explain
```

Markdown 链接示例：

```markdown
[解释 hello](mytools://tool/llm?agent=explain&text=hello)
```

## 行为

- 收到合法请求后，LLM 聊天在悬浮窗中新建一个使用该提示词的会话并显示悬浮窗；不会切换到主窗口页面。
- 会话标题由提示词名称和文本摘要组成；`text` 为空或纯空白时标题只有提示词名称。
- `text` 非空且当前服务商可用时，立即作为第一条消息发送。
- 当前提示词没有可用服务商或服务商缺少 API Key 时，不发送请求；`text` 非空时填入输入框，并显示缺少配置的提示。
- `text` 为空或纯空白时只打开一个空白会话，等待用户输入，不自动发送。
- 收到新请求会停止浮窗中正在进行的回复并新建会话；旧会话没有消息且输入框为空时会清理，正在主窗口使用的会话不会被清理。
- 关闭悬浮窗会停止正在进行的回复，并删除没有消息且输入框为空的会话，除非该会话正在主窗口中使用。
- 工具被禁用时，Shell 不会把请求交给 LLM 聊天。
- Deep Link 没有返回值。选中的文本会出现在进程命令行中，这是 Deep Link 的传输方式决定的；应用不会把它写入设置或日志，也不会放入窗口标题。
