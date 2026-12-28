# Native Messaging 协议

My Tools 提供 Chromium Native Messaging host，把浏览器扩展发送的指令转换为应用内的 Deep Link。本规范规定 host 的传输、消息信封、响应和分发规则；工具载荷由各工具自己的协议定义。

Native Messaging host 名称为 `app.mytools.desktop`。

## 传输与分帧

- 使用标准输入、标准输出传输消息。
- 每条消息是一帧：4 字节小端无符号整数表示消息体字节数，后面紧跟 UTF-8 JSON 消息体。
- 单条消息体最大为 8 MiB。
- 请求和响应都使用相同的帧格式。
- 同一连接上可以连续发送多条请求，每条请求对应一条响应。

## 请求信封

请求消息体是一个 JSON 对象：

```json
{
  "tool": "vocab",
  "data": {
    "...": "工具自己的载荷"
  }
}
```

| 字段 | 要求 |
| --- | --- |
| `tool` | 必填，非空字符串，指定目标工具 |
| `data` | 必填，合法 JSON；具体结构由目标工具协议定义 |

host 只校验信封和分发请求，不解释 `data` 的工具专属字段。无法识别的工具或不符合目标工具协议的载荷必须返回错误。

## 响应

成功响应：

```json
{"ok":true}
```

失败响应：

```json
{"ok":false,"error":"错误原因"}
```

失败时必须提供非空 `error` 字符串。

通用错误：

| 场景 | 错误信息 |
| --- | --- |
| 请求消息体不是合法 JSON | `invalid message: ...` |
| 缺少 `tool` | `tool is required` |
| 缺少 `data` 或 `data` 不是合法 JSON | `data is required` |
| 目标工具不存在或不支持 Native Messaging | `unsupported tool "<id>"` |

工具专属校验错误由目标工具定义，并放入 `error` 字段返回。

## 处理规则

- 单个请求校验失败、工具不支持或应用启动失败时，返回失败响应，并继续读取同一连接上的后续消息。
- 消息长度为 0、超过 8 MiB、消息体不完整或帧格式非法时，连接终止。
- 输入结束时 host 正常退出。
- 校验通过后，目标工具把 `data` 转换为等价的 `mytools:` Deep Link，应用据此异步打开对应工具。
- `{"ok":true}` 只表示请求已通过校验并已发起应用启动，不表示界面已打开、工具已切换或数据已保存。
- 实际界面操作遵循 Deep Link 的窗口切换、确认和排队规则。

## 工具协议

各工具的载荷格式见对应工具文档：

- [生词本 Native Messaging 协议](../internal/tools/vocab/docs/native-messaging.md)
- [生词本 Deep Link 协议](../internal/tools/vocab/docs/deep-link.md)
