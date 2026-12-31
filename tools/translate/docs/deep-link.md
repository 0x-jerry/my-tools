# 翻译 Deep Link 协议

外部程序通过以下 URI 让翻译工具在悬浮窗中翻译一段文本：

```text
mytools://tool/translate?action=translate&text=<URL 编码后的文本>
```

通用的 URI 校验、按工具 ID 分发和单实例转发规则见 [Deep Link 协议](../../../docs/deep-link.md)。

## 翻译规则

Shell 按工具 ID `translate` 把请求分发到翻译工具。翻译工具要求 query 包含以下参数：

| 参数 | 要求 |
| --- | --- |
| `action` | 必须是 `translate` |
| `text` | 必填，不能为空或纯空白；解析后保留原有空白、换行和 Unicode 字符 |

- `text` 使用 UTF-8 文本并进行 URL 查询参数编码。空格可以编码为 `+` 或 `%20`。
- 除 `action` 和 `text` 外的查询参数会被忽略。
- 编码后的完整 URI 不能超过 8192 字节。这一限制低于直接输入和选择工具栏动作的 10000 字符上限，用于适配通过命令行传递 Deep Link 的方式。
- 不符合上述格式、超过长度限制或 `text` 为空的请求不会弹出悬浮窗，也不会开始翻译。

## 示例

```text
mytools://tool/translate?action=translate&text=hello%20world
mytools://tool/translate?action=translate&text=%E4%BD%A0%E5%A5%BD
mytools://tool/translate?action=translate&text=first%0Asecond
```

Markdown 链接示例：

```markdown
[翻译 hello](mytools://tool/translate?action=translate&text=hello)
```

## 行为

- 收到合法请求后，翻译工具在鼠标附近显示或复用悬浮翻译窗，并立即开始翻译 `text`。
- 使用翻译设置中当前保存的引擎和语言方向，与翻译主页共享设置。
- 不打开或切换到翻译主页，也不修改主页中的输入和结果。
- 如果主页任务或模型安装正在进行，悬浮请求会等待；连续收到多个悬浮请求时只保留最新一个尚未开始的请求。
- 缺少当前语言方向所需的模型时，只显示缺少模型提示，不会自动下载。
- 工具被禁用时，Shell 不会把请求交给翻译工具。
- Deep Link 没有返回值；需要成功或失败信息时使用 [翻译 Native Messaging 协议](./native-messaging.md)。

选中的文本会出现在进程命令行中，这是 Deep Link 的传输方式决定的；应用不会把它写入设置或日志，也不会放入窗口标题。
