# 生词本 Native Messaging 协议

Native Messaging 请求中的 `vocab` 工具载荷用于让生词本新建一个未保存的词条草稿。

host 名称、分帧、外层信封和响应格式见 [Native Messaging 协议](../../../../docs/native-messaging.md)。

## 载荷

请求信封中的 `data` 必须是以下结构的 JSON 对象：

```json
{
  "action": "add",
  "word": "apple"
}
```

| 字段 | 要求 |
| --- | --- |
| `action` | 必须是 `add` |
| `word` | 必填，非空字符串；解析后去掉首尾空白 |

- 未知字段会被忽略。
- `word` 支持中文和其他 Unicode 文本。
- 校验失败时，错误信息放入响应的 `error` 字段。

## 错误信息

| 场景 | 错误信息 |
| --- | --- |
| `data` 无法解析为请求对象 | `invalid data: ...` |
| `action` 不是 `add` | `unsupported action "<action>"` |
| `word` 为空 | `word is empty` |

## 行为

校验通过后，载荷被转换为以下 Deep Link：

```text
mytools://tool/vocab?action=add&word=<URL 编码后的 word>
```

随后按照[生词本 Deep Link 协议](./deep-link.md)打开生词本并创建未保存草稿。草稿不会自动保存，仍需用户手动确认保存。
