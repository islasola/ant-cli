---
name: ant-search
description: |
  Search the web with LLM-optimized results via the ant CLI. Use this skill when the user wants to search the web, find articles, look up information, get recent news, discover sources, or says "search for", "find me", "look up", "what's the latest on", "find articles about", or needs current information from the internet. Returns relevant results with content snippets and metadata. Supports multiple search engines, domain filtering, time ranges, and content size control. Works with or without ZhiPu API key.
allowed-tools: Bash(ant *)
---

# ant search

Web search returning LLM-optimized results. Uses ZhiPu API when authenticated, falls back to DuckDuckGo/Bing scraping when not.

## Before running any command

If `ant` is not found on PATH, invoke the [`ant-onboarding`](../ant-onboarding/SKILL.md) skill — it handles install (npx / go install / direct download), auth, and skills setup.

If you want ZhiPu API results, authenticate first:

```bash
ant auth login
```

Without auth, search still works via headless browser fallback.

## When to use

- You need to find information on any topic
- You don't have a specific URL yet
- First step in the [workflow](../ant-cli/SKILL.md): **search** → extract → research

## Quick start

```bash
# Basic search
ant search "your query" --json

# More results
ant search "quantum computing" --count 20 --json

# Recent results
ant search "AI news" --recency oneWeek --json

# Domain-filtered
ant search "SEC filings" --domain sec.gov --json

# Detailed content
ant search "react hooks tutorial" --content-size high --json
```

## Options

| Option | Description |
|--------|-------------|
| `--engine` | `search_std` (default), `search_pro`, `search_pro_sogou`, `search_pro_quark` |
| `--count` | Number of results, 1-50 (default: 10) |
| `--intent` | Enable search intent recognition |
| `--domain` | Whitelist domain filter |
| `--recency` | `oneDay`, `oneWeek`, `oneMonth`, `oneYear`, `noLimit` (default) |
| `--content-size` | `medium` (default), `high` |
| `--fallback` | Enable browser fallback (default: true) |
| `--json` | Structured JSON output |

## Engine selection

| Engine | Source | Best for |
|--------|--------|----------|
| `search_std` | ZhiPu basic | General purpose (default) |
| `search_pro` | ZhiPu advanced | Higher recall, multi-engine |
| `search_pro_sogou` | Sogou/Tencent | Zhihu, Chinese content |
| `search_pro_quark` | Quark | Vertical content |

## Tips

- **Keep queries under 70 characters** — ZhiPu API limit.
- **Break complex queries into sub-queries** for better results.
- **Use `--domain`** to focus on trusted sources.
- **Use `--recency`** for recent information.
- **Without API key**, DuckDuckGo and Bing are used automatically.

## See also

- [ant-extract](../ant-extract/SKILL.md) — extract content from specific URLs
- [ant-research](../ant-research/SKILL.md) — comprehensive multi-source research
- [ant-dynamic-search](../ant-dynamic-search/SKILL.md) — context-isolated programmatic search
