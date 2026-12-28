# 生词本 Deep Link 协议

外部程序通过以下 URI 让生词本新建一个未保存的词条草稿：

```text
mytools://tool/vocab?action=add&word=<URL 编码后的词>
```

通用的 URI 校验、按工具 ID 分发、单实例转发、窗口切换和确认规则见 [Deep Link 协议](../../../../docs/deep-link.md)。

## 生词本规则

Shell 按工具 ID `vocab` 把请求分发到生词本。生词本要求 query 包含以下参数：

| 参数 | 要求 |
| --- | --- |
| `action` | 必须是 `add` |
| `word` | 必填，不能为空或纯空白；解析后去掉首尾空白 |

- `word` 使用 UTF-8 文本并进行 URL 查询参数编码。空格可以编码为 `+` 或 `%20`。
- 除 `action` 和 `word` 外的查询参数会被忽略。
- 不符合上述查询格式的请求不会被生词本处理。

## 示例

```text
mytools://tool/vocab?action=add&word=apple
mytools://tool/vocab?action=add&word=%E8%8B%B9%E6%9E%9C
mytools://tool/vocab?action=add&word=C%2B%2B
mytools://tool/vocab?action=add&word=two+words
```

对应词条分别为 `apple`、`苹果`、`C++`、`two words`。

Markdown 链接示例：

```markdown
[添加 apple](mytools://tool/vocab?action=add&word=apple)
```

## 行为

- 收到合法请求后，生词本打开一个新草稿，词条内容为解析出的 `word`，并开始查询释义。
- 如果生词本当前有未保存的修改，必须先确认是否放弃修改；确认后再用新词替换草稿。
- 草稿不会自动保存，仍需用户手动确认保存。
- Deep Link 没有返回值；需要成功或失败结果时使用 [生词本 Native Messaging 协议](./native-messaging.md)。
