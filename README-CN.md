# wang-ai

[English](README.md) | 简体中文 | [自动生成双语 API](docs/API.html)

纯 Wang 的 OpenAI-compatible Chat Completions 文本及工具协议层。构建请求
JSON、检查完整响应并增量解析 SSE 字节流；不负责网络连接、不接受 API Key、
不执行工具、不调用任何付费 AI 服务。Web 或游戏后端负责经过授权的 HTTP
传输、接口白名单、鉴权、用户同意以及实际工具执行。

- `BuildChat`：显式限制字节及 completion token 数；支持单选项角色消息、
  函数工具定义、已完成工具调用与结果 ID 匹配。
- `ParseChatResponse`：返回助手文本、结束原因、原始工具参数及可选
  token 统计。供应商错误只返回固定错误码，不回显敏感响应文本。
- `ValidateToolArguments`：验证完整工具参数为有界 JSON 对象。必须另行验证
  具体工具 schema、权限与用户指令，不自动执行模型产生的调用。
- `NewStreamDecoder`、`FeedStream`、`FinishStream`：字节级增量 SSE，
  支持 UTF-8 分包、LF/CRLF、data 多行及注释；返回 Delta、Usage、Done。
  要求终止原因及最终 DONE，拒绝截断、超限、无效 UTF-8 及终止后的新数据。
  工具参数分段可由调用者合并或使用以下组装器，不隐式发送或执行。
- `NewToolAssembler`、`FeedTools`、`FinishTools`：直接输入 SSE 原始分包，
  传输 EOF、终止原因及 DONE 全部确认后才发布完整有序调用。首次索引必须
  从零连续递增，后续分段允许交错；ID 唯一、名称和身份不可变化，完成时
  必须具备函数类型、ID、名称，原始参数完整保留且验证为 JSON 对象。失败不
  返回任何调用。最多 64 调用、单调用 256 KiB、总参数 1 MiB、单调用
  4,096 非空分段，另受 SSE 流限制。只处理调用数据，不自动执行；实时文本
  可单独使用原始解码器。单所有者，不修改内部状态。
- JSON 有界验证：最大 1 MiB、深度 48、token 100,000、解码后重复键拒绝；
  整数须在有符号 int64 范围内，十进制数字最多 32 字节，不支持指数记法。
  SSE 单事件最大 1 MiB、总流量最大 64 MiB、事件数最大 65,536，均可下调。
  单所有者使用，不直接修改解码器内部字段，未承诺任意供应商完整协议。

验证（Wang 1.0.9 当前语法、macOS arm64）：原始 8 VM + 8 Native，新增组装器 5 VM + 5 Native 定向测试，
无不支持项目；严格包检查及组装器调用者检查通过，9 个公共函数双语 HTML。全部是离线合成夹具；
未访问真实供应商、未使用密钥、无付费调用、未验证 TLS、WBC 或 Linux/Windows。
已公开 main。解码器由单所有者类处理自身状态，严格包检查通过，无所有权绕过。MIT。

独立子包 [wang-ai-https](https/README.md) 提供有界 Chat Completions JSON 和完整 SSE 工具调用的原生 Linux x64 TLS1.3 适配；根包保持无网络依赖。需独立可信端点、DER CA 及精确依赖锁，不自动调用服务商、执行工具、重试或明文回退。

官方编译器内置 **CWANG=0** HTTPS 安装依赖实际验证：13/13 JSON 对话、完整 SSE 工具组装、DONE 缺失/参数额度/媒体类型/JSON 错误、状态/重定向不重放、错误 CA/主机名、非法 token、超限/停顿；不执行工具、不调用真实供应商、不产生费用。精确 v3 四行锁不变，干净 HOME、Git-only PATH，获取后禁 Git 网络，运行子进程仅 CWANG0/空 PATH，无外部 TLS archive/工具链。物理 AArch64 Kiri 的 amd64 目标 guest，非物理 x64 性能、非真实服务或其他平台验收。详见 [子包收据](https/README.md)。

`ValidateChatResponse(response, maxBytes)` 将已类型化的成功模型应答与 `ParseChatResponse` 共用完成原因、工具调用、用量和已知文本负载字节校验，返回空字符串表示有效。它不重新序列化原始报文、不执行工具或鉴权，也不保证会话追加成功；原始报文仍独立检查 UTF-8、重复键和字节上限。

当前规范使用 `Ai` 依赖别名，内建 `JsonWire`/`Utf8`。`CWANG=0` 主平台源 VM 14/14，通过严格所有权检查（编译器 `1975465df82c`）；无真实服务请求。

## 有界文本嵌入

新增 `BuildEmbedding(model,inputsJson,dimensions,maxBytes)` 与 `ParseEmbeddingResponse(body,expectedModel,count,dimensions,maxBytes)`，纯报文处理，无网络调用。1–64 文本、1–8192 维、总值数不超过 32,768，单文本最多 16 KiB UTF-8、请求/响应最多 1 MiB（调用方可收紧）；输出模型名和连续索引必须与请求一致，成功返回行优先扁平 `List<float64>`，失败返回空列表。允许有界十进制与科学计数法（指数绝对值不超过 32、至多两位数字，分量绝对值不超过 10^12），为 binary64 近似表示，不承诺任意精度。重复解码键、错误维度、非数字及超限失败。Chat/工具参数原有数字语法不变。校验的是从调用方字符串转换后的报文长度，不承诺该转换的临时内存占用。尚无真实服务、向量库或语义检索支持。

官方 Wang1.1.0 macOS ARM64、CWANG=0：新用例实际 VM/WBC/Native 各 3/3；原聊天定向 VM 8/8；通过严格所有权检查，双语 API HTML 已由现有生成器重新生成。无凭据、外部调用、模型下载或其他平台验收。
