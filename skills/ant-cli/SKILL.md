---
name: ant-cli
description: |
  Web search, content extraction, and deep research via the ant CLI. Use this skill whenever the user wants to search the web, find articles, research a topic, look something up online, extract content from a URL, grab text from a webpage, or conduct in-depth research. Also use when they say "fetch this page", "pull the content from", "get the page at https://", "find me articles about", or reference extracting data from external websites. Works with or without a ZhiPu API key — automatically falls back to headless browser scraping.
allowed-tools: Bash(ant *)
---

# ant CLI

Web search, content extraction, and deep research. Returns JSON optimized for LLM consumption. Works with ZhiPu API when authenticated, automatically falls back to headless browser when not.

## Prerequisites

Check if ant is available:

```bash
ant --help
```

If not found, invoke the [`ant-onboarding`](../ant-onboarding/SKILL.md) skill — it handles install (npx / go install / direct download), auth, and skills setup.

Authenticate (optional — enables ZhiPu API for better results):

```bash
ant auth login
```

Without authentication, search and extract still work via headless browser fallback (DuckDuckGo, Bing).

## Workflow

Follow this escalation pattern — start simple, escalate when needed:

1. **Search** — No specific URL. Find pages, answer questions, discover sources.
2. **Extract** — Have a URL. Pull its content directly.
3. **Research** — Need comprehensive, multi-source analysis with citations.

| Need | Command | When |
|------|---------|------|
| Find pages on a topic | `ant search` | No specific URL yet |
| Get a page's content | `ant extract` | Have a URL |
| Deep research with citations | `ant research` | Need multi-source synthesis |

For detailed command reference, use the individual skill or run `ant <command> --help`.

## Output

All commands support `--json` for structured, machine-readable output.

```bash
ant search "react hooks" --json
ant extract "https://example.com/docs" --json
ant research "climate change impacts" --json
```

## Tips

- **Always quote URLs** — shell interprets `?` and `&` as special characters.
- **Use `--json` for agentic workflows** — every command supports it.
- **Works without API key** — falls back to browser automatically.
- **Use `--fallback=false`** to disable browser fallback and get clear API errors.
