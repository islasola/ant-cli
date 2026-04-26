---
name: ant-research
description: |
  Conduct deep AI-powered research with citations via the ant CLI. Use this skill when the user wants comprehensive analysis on a topic, needs multi-source synthesis, asks for a "deep dive", "comprehensive overview", "literature review", or says "research X", "investigate Y", "analyze Z". Combines web search with GLM model synthesis. Requires ZhiPu API key.
allowed-tools: Bash(ant *)
---

# ant research

AI-powered research combining web search with GLM model synthesis. Returns comprehensive answers with inline citations.

## Before running any command

Research **requires** a ZhiPu API key. Authenticate first:

```bash
ant auth login
```

If `ant` is not found on PATH, invoke the [`ant-onboarding`](../ant-onboarding/SKILL.md) skill — it handles install (npx / go install / direct download), auth, and skills setup.

## When to use

- You need comprehensive, multi-source analysis
- You want synthesized answers with citations, not just links
- Step 3 in the [workflow](../ant-cli/SKILL.md): search → extract → **research**

## Quick start

```bash
# Basic research
ant research "your topic" --json

# Stream output in real-time
ant research "climate change impacts" --stream

# Use a different model
ant research "quantum computing advances" --model glm-4 --json

# Use a specific search engine
ant research "AI regulation EU" --engine search_pro --json
```

## Options

| Option | Description |
|--------|-------------|
| `--model` | GLM model for synthesis (default: `glm-4-flash`) |
| `--engine` | Search engine (default: `search_pro`) |
| `--stream` | Stream the response in real-time |
| `--json` | Structured JSON output |

## Tips

- **Research requires API key** — no browser fallback for synthesis.
- **Use `--stream`** for long research topics to see progress.
- **glm-4-flash** is fast and free; use `glm-4` for more thorough analysis.
- **Combine with search first** — do a quick search to scope the topic, then research.

## See also

- [ant-search](../ant-search/SKILL.md) — find pages on a topic
- [ant-extract](../ant-extract/SKILL.md) — extract content from specific URLs
- [ant-dynamic-search](../ant-dynamic-search/SKILL.md) — context-isolated programmatic search
