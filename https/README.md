# wang-ai-https (opt-in native adapter)

Separate `wang-ai/https` package; root `wang-ai` remains transport-independent, without networking, credentials or TLS dependencies. This adapter combines the checked root Chat Completions JSON/SSE protocol with the verified optional `wang-http/https` transport. Explicit native TLS1.3 on Apple arm64 (current canonical proof) and Linux x64 musl (historical exact proof). No VM/WBC H1 TLS, other targets, real provider or public trust-store support.

## Use

- `NewEndpoint(url, dialEndpoint, trustedName, caDer, timeoutMs, maxResponseBytes)` receives independent trusted deployment configuration, not a user-supplied URL-derived allowlist: URI certificate hostname, exact numeric IPv4:port target with matching port, single explicit DER CA. Certificate bytes are bounded and copied; no bearer token is stored in endpoint.
- `CallChat(endpoint, bearerToken, model, messagesJson, toolsJson, maxCompletionTokens, maxRequestBytes)` builds and validates the non-streaming one-choice request. Sends fixed JSON content-type, JSON Accept, Bearer authorization only after authenticated TLS. A valid result preserves checked content, finish reason, exact tool arguments and usage. Does not execute or authorize tool calls.
- `CallTools(..., maxEventBytes, maxEvents, maxCalls, perCallBytes, totalArgumentBytes)` builds an SSE request and validates the complete bounded HTTP body using the root assembler. Complete calls only after terminal finish plus `[DONE]`; malformed/truncated/over-budget returns zero calls. This is **not live network token streaming**. No tool execution.
- Token is conservative ASCII Bearer token68, 1–4096 bytes; whitespace, CR/LF, internal padding and empty tokens fail before dial. Do not log credentials, prompts, request/response bodies, provider errors or tool arguments. Errors are fixed diagnostic codes without raw secrets. No credential lookup, provider-specific auth mechanism, billing, or live provider call occurs automatically.
- Network deadline 1–60000 ms, max request 1 MiB wire, response wire cap 128 B–4 MiB; JSON decoder up to 1 MiB, SSE limits explicit. Reject mismatched media types, non-identity content coding, unknown framing, invalid UTF-8/JSON, missing DONE. `TransportOk` represents complete framed HTTP, not application validity or 2xx. `UnknownOutcome=true` on dispatch transport or malformed response; even known HTTP error is not an application exactly-once or billing guarantee. No retries or redirects or plaintext/trust fallback. Use external authorization and reconcile unknown writes before issuing a new request.

## Immutable package installation

Use canonical `Ai`, `AiHttps`, `WangHttp`, and `WangHttps` code-visible names. The physical child subdirectory remains `https`. The external exact HTTP snapshot is `efa2511f6d8a63b89f3a1be14b043e4e487c2206`. In a consumer manifest declare:

```toml
[dependencies]
WangHttps = { git_package = { origin = "https://github.com/neko233-com/wang-http", branch = "main", subdir = "https" } }
AiHttps = { git_package = { origin = "https://github.com/neko233-com/wang-ai", branch = "main", subdir = "https" } }
```

`wang get . --install WangHttps --commit efa2511f6d8a63b89f3a1be14b043e4e487c2206 --install AiHttps --commit <reviewed exact AI child commit> --reachable` provisions four v3 rows, same snapshot per origin. Import `AiHttps`; preserve source lock and verify strict ownership offline. No automatic repin, runtime floating ref or legacy alias fallback. Existing historical results below are version-bound, not current canonical acceptance.


## Local native verification

`./scripts/RunNativeGate.sh <reviewed exact public AI commit>` verifies exact two-snapshot lock and builds the ordinary native static consumer using the compiler-owned stock0 provider and independent Go TLS1.3 synthetic loopback peer, generates disposable keys, runs cached Kiri Linux x64 with 1 CPU/256 MiB/network-none and cleans only own scratch. No external provider, credentials, tool execution or paid calls. Do not use insecure workaround if the target or archive is unavailable.

Source/fixture strict ownership check passed against the exact installed HTTP root/HTTPS snapshot and existing reviewed AI root (12 modules, 390 functions, 63 structs). The exact public application lock native gate passed; no production claim.

Historical external-archive same-snapshot gate (not stock0): AI root/child `62e987c5c91697237c8efd83281ca649464bc96d`, HTTP root/HTTPS `76aa1faa26665c7aea378f7d384d2caf575b30d1` (four v3 lock rows, two exact source snapshots). Strict installed consumer check, ordinary directory native static build, independent Go TLS1.3 Kiri Linux x64 network-none (1 CPU, 256 MiB) passed all 13 synthetic modes: JSON chat, split chunked SSE completed exact tool call, missing DONE, argument cap, wrong media, provider error redaction, 429 and redirect with no replay, wrong CA/name, invalid bearer rejected before dial, declared oversize and timeout. No tool execution or external provider. Compiler SHA-256 `4f940aed20630df90c8b32c869541f9eb2814d22dbcdb0903e45e769111fb2fd`; ELF SHA-256 `8628bd043d0e53bc9be68274b17a57819d16b95bf194facf8ffc31f7286cfc92`; TLS archive SHA-256 `d9a4841d8ef75e07b3368eba7b807633062fc2f7db82dc6148249639a4379aba`. Owned 96 MiB scratch removed; installed cache retained.

## Actual official stock0 installed gate

The default and only current fixture mode is `CWANG=0`; external TLS archive
variables (even empty) and mode1 are rejected before acquisition. No Cargo,
rustc, C compiler, SDK or external archive build in the gate. Use exact
reviewed compiler and explicitly reviewed prebuilt independent peer (absolute
path + SHA256), or maintainer-only offline preparation:
`CWANG=0 WANG_GATE_COMPILER=/absolute/reviewed/wang WANG_GATE_PREPARE_PEER=1 bash scripts/RunNativeGate.sh c256fcb77f72d356202702203f55292cdc51d30a`.
Go/OpenSSL/Docker are independent test tools only, not application dependencies.

Exact root/child `c256fcb77f72d356202702203f55292cdc51d30a`, HTTP root/HTTPS `76aa1faa26665c7aea378f7d384d2caf575b30d1`. Fresh isolated exact
four-row v3 lock SHA256 `85a9c5b8152bbd1025ed063e948505d72375dc9cce22657e884e24597e5b0ab3`, unchanged after check/build. Strict
12/405/63 modules/functions/structs, clean HOME and only approved Git on PATH
for source custody, explicit GIT_ALLOW_PROTOCOL=none after acquisition;
Wang child environment only CWANG=0 and empty PATH. Compiler Wang1.0.10
SHA256 `f7ccb9242241c86021b59973947b904c161ef6453d13c1d9850f3309998db9c6`, public core8b3b3140, unchanged.
Static Linux amd64 target ELF `29f327eb99e93da6b16b58e710494b235e3d06352f8562089549489344120303`, independent offline Go peer
`fcbc9629edf87a732ad09eb887e782dd4b0d5a4fde613ff5f18e1a4d8e5706a3`. **13/13 JSON chat, complete SSE tools, missing DONE/argument budget/media/bad JSON, status/redirect no replay, wrong CA/name, invalid token, oversize/stall; no tool execution, provider or billing.** Cached amd64 guest on physical AArch64 Kiri,
1 CPU/256 MiB/network-none, owned scratch and container cleaned.
No physical x64 throughput, real provider/cluster, other target or VM/WBC
TLS claim. Prior external archive results are historical only.

## Current canonical primary gate

Compiler `1975465df82c77aa5a1f0f45088ec0c3f355f11a955b85b089da4dc1e821930b`, explicit `CWANG=0`, exact AI root `fb8a4df16ddcca99aa6eb3693f990cc36e5df5e9` and HTTP `efa2511f6d8a63b89f3a1be14b043e4e487c2206`. Installed child graph strict 10/347/57; exact copied-source consumer (only dependency descriptors changed to local paths) strict 12/440/66. Apple arm64 native build with empty compiler PATH, binary SHA256 `f2fca9968af77c16add864904f65fb052f6b5148f814cd64d99c9c044bad11cd`, existing independent Go loopback peer 13/13 including trust, malformed, oversize, timeout and no replay. VM explicitly refuses `Net.TlsClientConfig` (`E_TLS_HOST_UNSUPPORTED` raw TLS only), not a supported HTTPS execution backend. No provider, real credentials, fees, or cross-platform claim.

- Canonical exact public installed graph `e61d5583ad33217097820d4749ab775c89518f1a` (AI root/HTTPS) + `efa2511f6d8a63b89f3a1be14b043e4e487c2206` (HTTP root/HTTPS), fresh four-row v3 lock `a5e5ab8c3ec2669e1b7cd3a8ecc70470cc7902e2a6b88d047e8d3b7007ac49eb` unchanged, strict 12/440/66 with Git-only PATH, network disabled after acquisition. Child lock records only external HTTP pins, allowing the consumer to resolve same-origin root and child together; no fallback or lock rewrite. Current 13/13 native evidence used byte-exact code and explicit local-path copies of these dependency sources, not a repeated cold native run.
