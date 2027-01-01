# wang-ai

English | [简体中文](README-CN.md) | [Generated bilingual API](docs/API.html)

A small, transport-independent OpenAI-compatible Chat Completions text and tool
protocol SDK in Wang. It prepares JSON bodies, validates completed responses and
incrementally decodes data-only server-sent events from byte chunks. It does not
call any AI provider, handle API keys, execute tool calls, or initiate network I/O.
This is intended as a reusable backend protocol layer; the game and Web backends
remain responsible for HTTP transport, endpoint policy, authorization, consent
and actual tool execution.

## Example

```wang
import "../src/Lib.wang" as Ai;

fn main() {
    const messages = r#"[{"role":"user","content":"Describe the next game quest."}]"#;
    const tools = r#"[{"type":"function","function":{"name":"GetQuest","parameters":{"type":"object","properties":{"id":{"type":"string"}}}}}]"#;
    const request = Ai.BuildChat("provider/model", messages, tools, true, 256, 65536);
    Assert(request.Ok);
    // Pass the body to an independently authorized, trusted HTTP transport.
    // Do not log prompts, tool results, credentials or provider response data.
}
```

## Contracts

- `BuildChat` supports one text choice, system/developer/user/assistant/tool role
  strings, function descriptors and completed tool-result linkage. Each request
  requires explicit completion token and byte limits. Duplicate tool names and
  unmatched tool messages are rejected; outstanding tool IDs must be satisfied
  before building the next request. Model IDs use a conservative ASCII subset.
  Implements `max_completion_tokens`, `stream` and optional usage stream options.
  It checks the documented subset; does not implement the provider's entire schema
  or normalize provider-specific options and unknown input properties.
- `ParseChatResponse` retains text, finish reason, function call IDs/names and
  raw argument strings, and optional exact nonnegative token counts.
  Provider errors are reported without echoing sensitive raw error data.
  No automatic execution: check `ValidateToolArguments` and independently
  authorize the tool and validate its tool-specific schema before any dispatch.
  JSON validation only checks a bounded object, not application permissions,
  schema compatibility, or the safety of the requested action.
- `NewStreamDecoder` / `FeedStream` / `FinishStream` accept fragmented bytes
  (including split UTF-8), LF/CRLF lines, multiple data lines and comments.
  Events distinguish Delta, Usage, Done. Tool calls can contain partial
  argument fragments; their index is exposed for caller-managed assembly or the
  checked assembler below.
  Require a terminal finish reason, at most one usage event after finish,
  and terminal `[DONE]`; refuse data or delta after terminal state. A malformed
  chunk fails closed and returns no partial events from that chunk. Earlier
  successfully yielded events remain caller-owned. Finish rejects truncated
  streams. No automatic token streaming, reconnection, HTTP chunking,
  compression, SSE reconnection fields, or multi-choice aggregation.
- `NewToolAssembler` / `FeedTools` / `FinishTools`: consume raw SSE byte
  chunks and publish complete tool calls only after transport EOF, an explicit
  `tool_calls` finish reason and terminal DONE. First appearances must use
  contiguous ascending indexes starting at zero; later fragments may interleave.
  Identity/name must not change, IDs must be unique, each call must include
  function type/name/ID by completion. Whole argument strings are preserved
  exactly and checked as JSON objects. Non-tool finish with pending calls,
  missing metadata, duplicate IDs, truncation, trailing invalid data and
  byte/fragment limit overflow poison the assembler; failures return no calls.
  Limits: 64 calls, 256 KiB per call, 1 MiB aggregate argument bytes and
  4,096 nonempty fragments per call, plus decoder stream limits. No partial
  call result is exposed through the feed API. Use the raw decoder separately
  for incremental display text; final call data is not authorization or execution.
  The assembler is single-owner; never mutate its internal state.
- JSON input is checked as UTF-8, with bounded scanner depth (48), token count
  (100,000), document bytes (1 MiB maximum), key length (4 KiB maximum)
  and duplicate decoded object-key rejection. Integer values must fit signed
  int64. Decimal tokens are limited to 32 bytes and exponent notation is
  intentionally unsupported to avoid host floating-point overflow. This
  subset does not promise arbitrary JSON numeric precision. Stream per-event
  cap is 1 MiB, total stream cap 64 MiB and event-count cap 65,536,
  caller-configurable downward; the decoder keeps a bounded line buffer.
- Request and response roles/messages, tool schemas and extension fields
  are not a replacement for the selected provider's validation. Decoder
  assumes exactly one textual chat-completion choice. Usage counts are
  accepted up to the exact portable JavaScript-safe integer bound, and are
  not pricing estimates. The decoder and its exposed fields are single-owner;
  callers must not mutate internal state or share it across tasks.

## Local verification

```sh
wang test tests/Ai.test.wang --strict -j 1
wang test tests/Ai.test.wang --strict --native -j 1
wang test tests/ToolAssembly.test.wang --strict -j 1
wang test tests/ToolAssembly.test.wang --strict --native -j 1
wang run tools/GenerateApi.wang
```

Current local Wang 1.0.9 syntax (immutable `const`, mutable `var`, `@Test`),
Apple Silicon macOS: 8 original VM and 8 original native tests passed at the decoder stage, plus 5 VM and 5 native focused assembler tests, zero unsupported. Strict package and assembler consumer checks pass.
Real malformed JSON, escaped duplicate keys, numeric overflow, malformed UTF-8,
tool linkage, exact usage, split byte streams and terminal validation were
tested with offline synthetic fixtures. The nine public function signatures
have deterministic generated English/Chinese HTML; class fields are not
individually documented by this generator. No external network, real provider,
paid calls, TLS, native network I/O, WBC or Linux/Windows tests were performed.

Protocol reference: [OpenAI Chat API](https://developers.openai.com/api/reference/resources/chat).
For new OpenAI-specific integrations, the Responses API is a separate protocol;
this SDK deliberately targets the widely used Chat Completions-compatible
shape rather than claiming universal provider compatibility.

Public main. Decoder ownership mutation now resides in its single-owner class; strict package check passes without ownership bypass.
MIT license.

Optional [wang-ai-https](https/README.md) is a separate native Linux x64 TLS1.3 adapter for bounded Chat Completions JSON and completed SSE tool assembly. Root remains transport-independent; child uses independently trusted endpoint/DER CA and exact installed dependency snapshots, no automatic provider call, tool execution, retry or plaintext fallback.

Actual compiler-owned official **CWANG=0** HTTPS installed gate: 13/13 JSON chat, complete SSE tools, missing DONE/argument budget/media/bad JSON, status/redirect no replay, wrong CA/name, invalid token, oversize/stall; no tool execution, provider or billing. Exact frozen four-row v3 lock unchanged, Git-only compiler PATH, no external archive/toolchain. See [child reproducibility receipt](https/README.md). AArch64 Kiri host with amd64 target guest; no real service/physical x64 or other platform claim.

`ValidateChatResponse(response, maxBytes)` checks a successful already-typed model reply against the same finish/tool-call/usage contract used by `ParseChatResponse`, including known semantic payload text bytes. Empty string means valid. This does not reconstruct raw provider JSON, detect prior duplicate keys already collapsed by a custom model, execute tools, authorize a request or guarantee session append. Raw wire parsing retains its independent UTF-8, duplicate-key and byte-budget checks.

Current canonical source: `Ai` consumer alias and `JsonWire`/`Utf8` built-ins; verified `CWANG=0` primary source VM 14/14, strict ownership clean (compiler `1975465df82c`). No provider traffic.

## Bounded text embeddings

The root package also supports an additive OpenAI-compatible embeddings **wire subset**, without network I/O, credentials, automatic provider selection or vector storage.

- `BuildEmbedding(model,inputsJson,dimensions,maxBytes)` accepts a JSON array of 1–64 nonempty strings (each at most 16 KiB of decoded UTF-8), 1–8192 dimensions and at most 32,768 total vector values. Supplies explicit `encoding_format: "float"` and dimensions. Requests are capped by the caller at up to 1 MiB. This targets models that support explicit dimensions; providers/models with different requirements can be handled by independent adapters.
- `ParseEmbeddingResponse(body,expectedModel,count,dimensions,maxBytes)` requires a whole UTF-8 JSON object with exact model ID, `object: "list"`, 1–64 rows in contiguous input index order, each `object: "embedding"` and exact dimension count. Success returns a row-major flattened `List<float64>` with `Count` and `Dimensions`; offset is row * Dimensions. Failures return an empty list. Accepts signed int64 and bounded decimal/scientific number tokens (scientific mantissa at most 32 bytes, signed exponent magnitude ≤32 using at most two digits); numeric component magnitude at most 10^12. This is a bounded binary64 approximation, not preservation of arbitrary decimal precision. Duplicate decoded keys, wrong model/index/count/dimensions, nonnumeric values and out-of-contract magnitudes refuse. Usage fields are not returned; unknown fields are ignored after bounded wire validation. No vector normalization, base64 embedding, semantic search, external service or interoperability guarantee.
- Accepted wire bytes are checked after converting caller-owned strings; not a bound on that transient conversion allocation. Same JSON depth/token/key bounds as chat. Chat/tool numeric grammar remains unchanged (no exponent notation).

Wang1.1.0 official macOS ARM64 compiler c91f029a0c06ccb59a06b695a1cb67923c8db8f04a6536876f4df45727f9c72c, explicit CWANG=0: root and new fixture strict ownership clean; new offline synthetic tests passed VM 3/3, WBC 3/3 and native AOT 3/3 (zero unsupported); directly affected prior chat suite VM 8/8. Bilingual API HTML regenerated through the existing Wang generator. No provider calls, credentials, model downloads, vector database, quality or other-target tests.
