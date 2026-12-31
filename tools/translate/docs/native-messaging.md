# 翻译 Native Messaging 协议

Native Messaging 请求中的 `translate` 工具载荷用于让翻译工具在悬浮窗中翻译一段文本。

host 名称、分帧、外层信封和响应格式见 [Native Messaging 协议](../../../docs/native-messaging.md)。

## 载荷

请求信封中的 `data` 必须是以下结构的 JSON 对象：

```json
{
  "action": "translate",
  "text": "hello world"
}
```

| 字段 | 要求 |
| --- | --- |
| `action` | 必须是 `translate` |
| `text` | 必填，非空字符串；保留首尾空白、换行和 Unicode 字符 |

- 未知字段会被忽略。
- `text` 为纯空白时视为空文本。
- 构造出的完整 Deep Link 不能超过 8192 字节。
- 校验失败时，错误信息放入响应的 `error` 字段。

## 错误信息

| 场景 | 错误信息 |
| --- | --- |
| `data` 无法解析为请求对象 | `invalid data: ...` |
| `action` 不是 `translate`，包括缺少 `action` | `unsupported translate action: "<action>"` |
| `text` 为空或纯空白 | `translate text is empty` |
| 编码后的 Deep Link 超过 8192 字节 | `translation link is too long` |

## 行为

校验通过后，载荷被转换为以下 Deep Link：

```text
mytools://tool/translate?action=translate&text=<URL 编码后的 text>
```

随后按照[翻译 Deep Link 协议](./deep-link.md)显示或复用悬浮翻译窗并开始翻译。请求不会打开翻译主页，也不会修改主页中的输入和结果。

`{"ok":true}` 只表示载荷校验通过并已发起应用启动，不表示悬浮窗已经显示或翻译已经完成。翻译失败、缺少模型等结果只显示在应用内。

`text` 会进入启动参数和 Deep Link，因此应用日志只记录工具 ID 或脱敏后的路径，不记录完整载荷和链接。
