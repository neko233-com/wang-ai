# wang-ai-https

Read `.agents/skills/wang-ai-https/SKILL.md`. Keep root wang-ai pure; this child uses an explicit immutable two-snapshot consumer lock. Never log secrets or invoke external providers/tools in tests. Use bounded independent local TLS fixture, no GitHub Actions.
