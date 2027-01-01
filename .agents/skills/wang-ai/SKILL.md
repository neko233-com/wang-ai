---
name: wang-ai
description: "Build bounded compatible Chat Completions payloads and assemble SSE tool calls."
---

<!-- wang-library-agent-skill:v1 -->
# wang-ai

Use the exact package API, not a guessed standard-library equivalent.

- Package: `wang-ai`, manifest version `0.1.0`, entry `src/Lib.wang`.
- Source revision: `4523ab73798e0ccb1d8c60842ddf3cbb9410b618` (reviewed source, not a release tag).
- Catalog source evidence: `62e987c5c91697237c8efd83281ca649464bc96d` (historical proof may differ from the source revision).
- Declared dependency aliases: none. Preserve a checked lock and the configured shared cache.
- Read `wang.toml`, `src/Lib.wang`, and `README.md` before implementing a consumer; exact signatures and limitations live there. Relative imports are case-sensitive.
- For a new consumer, the named-ref descriptor is `Ai = { git = "https://github.com/neko233-com/wang-ai", branch = "main" }` under `[dependencies]`. Verify the resolved commit against the source you reviewed and retain its exact lock. Import with `import Ai;`. Do not silently update an existing lock.

## Choose the API

`BuildChat`, `ParseChatResponse`, `ValidateChatResponse`, `ValidateToolArguments`, `NewToolAssembler`, `FeedTools`, `FinishTools`

- Feed raw bytes to bounded assembler, require transport EOF plus explicit finish/DONE, then validate completed tool-specific schema and independently authorize.
- Optional HTTPS adapter is a separate same-repo child (https/README.md and https/.agents/skills/wang-ai-https/SKILL.md): install exact HTTP root+HTTPS first then AI root+adapter; retain four-row v3 application lock.

## Boundaries

- Root protocol SDK has no provider network or credentials; optional native Linux x64 HTTPS child requires explicit trusted numeric endpoint, hostname, DER CA and caller-provided bearer, completed response only. No real provider/paid calls or tool execution. Invalid/truncated data yields no completed calls; never execute partial deltas.

## Local validation

- Start with `wang check .`; run only the affected existing test group(s): `tests/Ai.test.wang`, `tests/ToolAssembly.test.wang`.
- Example from repo root: `wang test tests/Ai.test.wang --strict -j 1` and `wang test tests/Ai.test.wang --strict --native -j 1`. These are commands, not new verification receipts. Use only the changed test group during development; use explicit synthetic/local service fixtures and remove only owned scratch processes/files.
- If the checked compiler or dependency rejects older syntax, migrate intentionally with tests; never disable ownership to hide a diagnostic. Do not claim TLS, live service, platform or production acceptance beyond actual evidence.

- `ValidateChatResponse(response,maxBytes)` is the canonical successful typed-model contract shared with raw parser; known text bytes budget (not serialized wire length), exact tool shape/duplicate IDs/finish/usage, returns empty on valid. No duplicate serialization/parsing. Raw duplicate-key/UTF-8 checks remain independent. Exact compiler286b typed/wire contract strict VM/WBC/native1/1 each, directly affected existing parse1 VM and malformed/duplicate2 WBC; no network or provider fees.

## Embedding wire subset

`BuildEmbedding` prepares a bounded text array with explicit dimensions and float encoding. `ParseEmbeddingResponse` validates the exact expected model/count/dimensions and contiguous row indexes, then returns an owned row-major flattened `List<float64>`; failures expose no partial vectors. Explicit bounds: inputs 1–64, each 1–16384 decoded UTF-8 bytes, dimensions 1–8192 and total ≤32768, wire up to 1MiB; scientific exponent magnitude ≤32 and component magnitude ≤10^12. Numeric conversion is binary64 approximation, not arbitrary precision. This embedding-only number grammar does not change chat/tool parsing. No network, provider, vector search or model runtime. Test only affected `tests/Embedding.test.wang` under CWANG=0 (VM/WBC/native), and chat regression if shared scanner changes; use exact approved source pins.
