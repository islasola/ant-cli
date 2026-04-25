# ant-search CLI Design Spec

## Context

Build `ant`, a CLI tool that wraps the ZhiPu (智谱) Web Search and Reader APIs with automatic fallback to headless browser scraping when no API key is available or the API fails. The tool follows the Tavily CLI pattern: a Go binary + SKILL.md skill files that teach Claude Code to invoke it via `Bash(ant *)`.

## Architecture

```
ant-search/
├── cmd/
│   └── ant/
│       └── main.go            # Entrypoint
├── internal/
│   ├── api/                   # ZhiPu API client
│   │   ├── client.go          # HTTP client, auth, base URL
│   │   ├── search.go          # POST /paas/v4/web_search
│   │   ├── reader.go          # POST /paas/v4/reader
│   │   └── chat.go            # Chat API for research synthesis
│   ├── browser/               # Headless browser fallback
│   │   ├── extract.go         # Page extraction via chromedp
│   │   └── search.go          # Search engine scraping (DDG, Bing, Quark)
│   ├── auth/                  # API key management
│   │   └── auth.go            # login, key storage, env var fallback
│   ├── output/                # Output formatting
│   │   └── format.go          # JSON, text, table rendering
│   └── config/
│       └── config.go          # ~/.ant/config.json read/write
├── skills/                    # SKILL.md files
│   ├── ant-cli/SKILL.md
│   ├── ant-search/SKILL.md
│   ├── ant-extract/SKILL.md
│   ├── ant-research/SKILL.md
│   └── ant-dynamic-search/SKILL.md
├── go.mod
├── go.sum
└── Makefile
```

## CLI Commands

### `ant auth login`

Interactive prompt for API key. Stores in `~/.ant/config.json`:
```json
{"api_key": "xxx", "default_engine": "search_std"}
```
Also reads `ZAI_API_KEY` env var as fallback when no stored key exists.

### `ant search "query"`

Primary: calls `POST https://open.bigmodel.cn/api/paas/v4/web_search`.
Fallback: scrapes DuckDuckGo, Bing, Quark via chromedp.

Flags:
- `--engine` (search_std|search_pro|search_pro_sogou|search_pro_quark, default: search_std)
- `--count` (1-50, default: 10)
- `--intent` (bool, default: false) — enable intent recognition
- `--domain` (string) — whitelist domain filter
- `--recency` (oneDay|oneWeek|oneMonth|oneYear|noLimit, default: noLimit)
- `--content-size` (medium|high, default: medium)
- `--json` — structured JSON output
- `--fallback` (bool, default: true) — enable/disable browser fallback

Output (JSON mode):
```json
{
  "query": "original query",
  "source": "zhipu|browser",
  "results": [
    {"title": "...", "url": "...", "content": "...", "media": "...", "publish_date": "..."}
  ]
}
```

### `ant extract "url"`

Primary: calls `POST https://open.bigmodel.cn/api/paas/v4/reader`.
Fallback: headless browser via chromedp, HTML-to-markdown conversion.

Flags:
- `--format` (markdown|text, default: markdown)
- `--timeout` (default: 20s)
- `--retain-images` (bool)
- `--json` — structured output with metadata
- `--fallback` (bool, default: true)

Output (JSON mode):
```json
{
  "url": "...",
  "title": "...",
  "content": "...",
  "source": "zhipu|browser",
  "links": ["..."]
}
```

### `ant research "topic"`

Calls Chat API with web_search tool enabled. Uses a GLM model to synthesize a comprehensive answer with citations. Falls back to search (API or browser) + local synthesis if Chat API unavailable.

Flags:
- `--model` (default: glm-4-flash)
- `--engine` (search engine for web_search tool)
- `--json` — structured output
- `--stream` — stream the response

Output: Synthesized answer with inline citations referencing search results.

### `ant skills install`

Copies SKILL.md files from the embedded `skills/` directory to `~/.claude/skills/` and creates the symlink structure. Mirrors `tvly skills install`.

Flags:
- `--path` (custom install path, default: `~/.claude/skills/`)

## Headless Browser Fallback (chromedp)

### Search Scraping

When ZhiPu API is unavailable:
1. Try DuckDuckGo HTML (`html.duckduckgo.com/html/?q=query`) — no JS required, fast
2. If count not met, try Bing (`bing.com/search?q=query`)
3. If count not met, try Quark (mobile user-agent)
4. Parse result titles, URLs, and snippets into unified `search_result` struct

### Page Extraction

When ZhiPu Reader is unavailable:
1. Launch chromedp headless browser
2. Navigate to URL, wait for DOMContentLoaded (or networkIdle for SPAs)
3. Extract rendered HTML
4. Convert to markdown using `JohannesKaufmann/html-to-markdown`
5. Extract metadata (title, description, links)

### Dependency

Requires Chrome/Chromium installed on the system. chromedp connects to system Chrome. No bundled browser.

## Skills

5 SKILL.md files with `allowed-tools: Bash(ant *)`:

### ant-cli (umbrella)
Escalation workflow: search → extract → research. When to use each command. Cross-references to other skills.

### ant-search
`ant search` usage, all flags, examples for common patterns. Tips on engine selection.

### ant-extract
`ant extract` usage, format options, when to use vs search.

### ant-research
`ant research` usage, model selection, streaming output.

### ant-dynamic-search
PTC (Programmatic Tool Calling) pattern. Pipes `ant search --json` through Python for filtering, context isolation. Multi-turn: save raw results to `/tmp/`, explore, then extract targeted content.

## Key Dependencies

```
github.com/spf13/cobra          # CLI framework
github.com/chromedp/chromedp    # Headless browser
github.com/JohannesKaufmann/html-to-markdown  # HTML→markdown
```

No ZhiPu SDK dependency — direct HTTP calls with `net/http` and `encoding/json`.

## Authentication

- `ant auth login` stores API key in `~/.ant/config.json`
- Fallback: `ZAI_API_KEY` env var
- If neither available, only browser fallback commands work
- Auth header: `Authorization: Bearer <api_key>`

## Error Handling

- API errors: display human-readable message, auto-fallback if `--fallback=true`
- Browser errors: if Chrome not found, suggest installation
- Network errors: retry once with backoff
- Error codes from ZhiPu: 1701 (concurrency), 1702 (no engine), 1703 (no data)

## Verification

1. `go build ./cmd/ant && ant auth login` — verify auth flow
2. `ant search "golang generics" --json` — verify search with API
3. `ant search "test" --json` with no API key — verify browser fallback
4. `ant extract "https://example.com" --json` — verify extraction
5. `ant research "climate change impacts" --json` — verify research synthesis
6. `ant skills install` — verify skills install to ~/.claude/skills/
7. In Claude Code: `/ant-search test query` — verify skill invocation
