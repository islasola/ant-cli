---
name: ant-dynamic-search
description: |
  Programmatic web search with context isolation. Use this skill for any research task where you need to search the web, filter results, and extract specific information — without polluting your context window with raw HTML and boilerplate. This is the default skill for web research with ant. Triggered by "search for", "look up", "find", "research", "what's the latest on", or any query that requires current web information.
allowed-tools: Bash(ant *), Bash(python3 *), Bash(uv run *), Bash(jq *)
---

# ant Dynamic Search

Search the web, filter results, and extract content so that **raw search data never enters your context window**. Only your curated `print()` output comes back.

## Why this matters

A typical `ant search --content-size high` returns 10 results with detailed content — potentially 50K+ characters of raw text. By processing results inside a Python script, only your `print()` output enters context — typically **1-3K characters** of pure signal.

## Before running any command

If `ant` is not found on PATH, invoke the [`ant-onboarding`](../ant-onboarding/SKILL.md) skill — it handles install (npx / go install / direct download), auth, and skills setup.

## Core Rule

**NEVER** run `ant` as a bare command without processing. Always pipe output through Python so you control what enters your context.

```bash
# WRONG — raw results flood your context
ant search "quantum computing" --json

# RIGHT — only your print() output enters context
ant search "quantum computing" --json 2>/dev/null | python3 -c "
import json, sys
data = json.load(sys.stdin)
for r in data['results']:
    print(f'{r[\"title\"]}')
    print(f'  {r[\"url\"]}')
    print(f'  {r[\"content\"][:150]}')
"
```

## JSON Schemas

### ant search --json

```json
{
  "query": "string",
  "source": "zhipu|browser",
  "results": [
    {
      "title": "string",
      "url": "string",
      "content": "string",
      "media": "string",
      "publish_date": "string"
    }
  ]
}
```

### ant extract --json

```json
{
  "url": "string",
  "title": "string",
  "content": "string",
  "source": "zhipu|browser",
  "links": ["string"]
}
```

## Execution modes

**Pipe mode** — for simple filters (3-5 lines). Pipe ant output into `python3 -c`:

```bash
ant search "query" --json 2>/dev/null | python3 -c "
import json, sys
data = json.load(sys.stdin)
for r in data['results'][:5]:
    print(f'{r[\"title\"]}')
    print(f'  {r[\"url\"]}')
"
```

**Heredoc mode** — for anything more complex. Single Bash call, clean multi-line Python:

```bash
python3 << 'PYEOF'
import json, subprocess
raw = subprocess.check_output(
    ['ant', 'search', 'query', '--json'],
    stderr=subprocess.DEVNULL
)
data = json.loads(raw)
for r in data['results']:
    print(f"{r['title']}")
    print(f"  {r['url']}")
PYEOF
```

**Script mode** — only for reusable scripts. Do NOT write one-shot scripts to `/tmp/`. Use heredocs instead.

## Multi-turn iteration

For complex queries, save raw results to `/tmp/` and explore across turns.

### Turn 1: Search and triage

```bash
python3 << 'PYEOF'
import json, subprocess

raw = subprocess.check_output(
    ['ant', 'search', 'solid-state battery 2025', '--count', '10', '--json'],
    stderr=subprocess.DEVNULL
)
data = json.loads(raw)

with open('/tmp/ant_results.json', 'w') as f:
    json.dump(data, f)

print(f'{len(data["results"])} results saved (source: {data["source"]})\n')
for i, r in enumerate(data['results']):
    print(f'[{i}] {r["title"][:80]}')
    print(f'    {r["url"]}')
    print(f'    {r["content"][:120]}')
    print()
PYEOF
```

### Turn 2: Extract from best results

```bash
python3 << 'PYEOF'
import json, subprocess

results = json.load(open('/tmp/ant_results.json'))

for r in results['results'][:3]:
    try:
        raw = subprocess.check_output(
            ['ant', 'extract', r['url'], '--json'],
            stderr=subprocess.DEVNULL, timeout=30
        )
        page = json.loads(raw)
        print(f'## {page["title"]}')
        print(f'URL: {page["url"]}\n')
        content = page['content']
        for para in content.split('\n\n'):
            if len(para.strip()) > 80:
                print(para.strip()[:300])
                print()
        print('---\n')
    except Exception:
        continue
PYEOF
```

## Fallback: jq

When `python3` is unavailable, use `jq` for basic filtering:

```bash
ant search "query" --json 2>/dev/null | jq '.results[:3] | .[] | {title, url, content}'
```
