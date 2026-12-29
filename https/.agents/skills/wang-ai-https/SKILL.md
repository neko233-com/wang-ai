---
name: wang-ai-https
description: Use the opt-in native HTTPS Chat Completions and completed SSE tool adapter with explicit trust and no execution.
---

- `wang-ai-https`, entry `src/Lib.wang`; same-snapshot parent `ai` and exact external `http`/`https` `76aa1faa26665c7aea378f7d384d2caf575b30d1`. Read package manifest/lock and README. Install exact external HTTPS first then exact AI child using explicit `--reachable` (Wang a1e0a916 or newer, authorized named branch ancestry max depth 512); preserve four-row v3 application lock (root+child per snapshot).
- `NewEndpoint` requires independent trusted name, numeric dial endpoint, DER CA; no credential in config. `CallChat` validates single-choice JSON; `CallTools` validates complete bounded SSE body and terminal tool assembly, not streaming or execution. Pass explicit Bearer token; never log secrets, prompts, arguments, response bodies or provider errors.
- Check `Ok`, `TransportOk`, `HttpStatus`, `UnknownOutcome`. Malformed/timeout after dispatch is uncertain; reconcile before externally retrying. No automatic retry, redirect, tool execution, plaintext fallback or trust bypass. Return empty failure content/calls. Use explicit byte/token/event/call limits and content-type policy.
- Only explicit Linux x64 native TLS1.3 verified (actual exact source 62e987c5c91697237c8efd83281ca649464bc96d, 13 local synthetic modes); no VM/WBC/other native target, system trust store, real provider/payment, or tool authorization claim. Use ordinary consumer `wang check . --ownership`, `./scripts/RunNativeGate.sh <reviewed exact AI commit>` for bounded synthetic local proof; no external provider or GitHub Actions. Preserve shared cache and clean only owned scratch.
