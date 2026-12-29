---
name: wang-ai
description: "Build bounded compatible Chat Completions payloads and assemble SSE tool calls."
---

<!-- wang-library-agent-skill:v1 -->
# wang-ai

Use the exact package API, not a guessed standard-library equivalent.

- Package: `wang-ai`, manifest version `0.1.0`, entry `src/Lib.wang`.
- Source revision: `acb86819b9d467fdf020ae98edb0f72a29f2d342` (reviewed source, not a release tag).
- Catalog source evidence: `acb86819b9d467fdf020ae98edb0f72a29f2d342` (historical proof may differ from the source revision).
- Declared dependency aliases: none. Preserve a checked lock and the configured shared cache.
- Read `wang.toml`, `src/Lib.wang`, and `README.md` before implementing a consumer; exact signatures and limitations live there. Relative imports are case-sensitive.
- For a new consumer, the named-ref descriptor is `ai = { git = "https://github.com/neko233-com/wang-ai", branch = "main" }` under `[dependencies]`. Verify the resolved commit against the source you reviewed and retain its exact lock. Import with `import ai;`. Do not silently update an existing lock.

## Choose the API

`BuildChat`, `ParseChatResponse`, `ValidateToolArguments`, `NewToolAssembler`, `FeedTools`, `FinishTools`

- Feed raw bytes to bounded assembler, require transport EOF plus explicit finish/DONE, then validate completed tool-specific schema and independently authorize.

## Boundaries

- No provider network, credentials, tool execution or paid calls. Invalid/truncated data yields no completed calls; never execute partial deltas.

## Local validation

- Start with `wang check .`; run only the affected existing test group(s): `tests/Ai.test.wang`, `tests/ToolAssembly.test.wang`.
- Example from repo root: `wang test tests/Ai.test.wang --strict -j 1` and `wang test tests/Ai.test.wang --strict --native -j 1`. These are commands, not new verification receipts. Use only the changed test group during development; use explicit synthetic/local service fixtures and remove only owned scratch processes/files.
- If the checked compiler or dependency rejects older syntax, migrate intentionally with tests; never disable ownership to hide a diagnostic. Do not claim TLS, live service, platform or production acceptance beyond actual evidence.
