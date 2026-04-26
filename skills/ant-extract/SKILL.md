---
name: ant-extract
description: |
  Extract clean markdown or text content from URLs via the ant CLI. Use this skill when the user has one or more URLs and wants their content, says "extract", "grab the content from", "pull the text from", "get the page at", "read this webpage", or needs clean text from web pages. Handles JavaScript-rendered pages via headless browser fallback. Works with or without ZhiPu API key.
allowed-tools: Bash(ant *)
---

# ant extract

Extract clean markdown or text content from a URL. Uses ZhiPu Reader API when authenticated, falls back to headless browser (chromedp) when not.

## Before running any command

If `ant` is not found on PATH, invoke the [`ant-onboarding`](../ant-onboarding/SKILL.md) skill — it handles install (npx / go install / direct download), auth, and skills setup.

## When to use

- You have a specific URL and want its content
- You need text from JavaScript-rendered pages
- Step 2 in the [workflow](../ant-cli/SKILL.md): search → **extract** → research

## Quick start

```bash
# Basic extraction
ant extract "https://example.com/article" --json

# Text format
ant extract "https://example.com/article" --format text --json

# With images retained
ant extract "https://example.com/docs" --retain-images --json

# Longer timeout for slow pages
ant extract "https://slow-site.com" --timeout 60 --json
```

## Options

| Option | Description |
|--------|-------------|
| `--format` | `markdown` (default) or `text` |
| `--timeout` | Max wait time in seconds (default: 20) |
| `--retain-images` | Keep images in output |
| `--fallback` | Enable browser fallback (default: true) |
| `--json` | Structured JSON output |

## Tips

- **Try markdown first** — usually gives the best results.
- **Set `--timeout` higher** for slow or JS-heavy pages.
- **Browser fallback uses chromedp** — requires Chrome/Chromium installed.
- If search results already contain the content you need, skip the extract step.

## See also

- [ant-search](../ant-search/SKILL.md) — find pages when you don't have a URL
- [ant-research](../ant-research/SKILL.md) — comprehensive multi-source research
