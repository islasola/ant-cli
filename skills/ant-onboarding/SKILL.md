---
name: ant-onboarding
description: Use when a user wants to install, configure, or set up the ant CLI for the first time — including when `ant` is not on PATH and the user expresses intent to use it. Walks through binary install (npx / go install / direct download), optional ZhiPu API authentication, and Claude Code skills installation. Triggers on phrases like "set up ant", "install ant-cli", "how do I get started with ant", "I want to use ant".
allowed-tools: Bash(command -v ant), Bash(ant *), Bash(go install *), Bash(npx *), Bash(curl *), Bash(uname *)
---

# ant onboarding

One-shot setup for the `ant` CLI: binary install, auth, skills install, verify.

## When to use

- User mentions installing, configuring, or "getting started with" `ant`
- `ant` is not on PATH but the user wants to run an ant command
- A sibling skill (`ant-search`, `ant-extract`, `ant-research`, `ant-cli`, `ant-dynamic-search`) reports the binary is missing

## Steps

Run them in order. Skip a step only if its check already passes.

### 1. Detect existing install

```bash
command -v ant
```

If this prints a path, jump to step 3.

### 2. Install the binary

Pick the path that matches the user's environment. Default to **A** unless the user has a clear preference.

**A. npx (no Go toolchain needed, broadest)**

```bash
npx -y @islasola/ant-cli@latest --version
```

This downloads the matching prebuilt binary on first run and shells it via `npx`. Subsequent `npx @islasola/ant-cli ...` reuses the cache.

**B. Go install (Go 1.26+)**

```bash
go install github.com/islasola/ant-cli/cmd/ant@latest
```

Requires `$(go env GOPATH)/bin` to be on PATH.

**C. Direct binary (anyone)**

```bash
# Detect platform
OS=$(uname -s); ARCH=$(uname -m)
# e.g. Darwin/arm64, Linux/x86_64
curl -L "https://github.com/islasola/ant-cli/releases/latest/download/ant_${OS}_${ARCH}.tar.gz" \
  | tar -xz -C /usr/local/bin ant
chmod +x /usr/local/bin/ant
```

Verify:

```bash
ant --version
```

### 3. (Optional) Authenticate with ZhiPu

The ZhiPu API gives higher-quality search results. Without it, ant falls back to DuckDuckGo + Bing scraping — still works, just less polished.

Ask the user: "Do you have a ZhiPu API key, or want to skip auth and use the free fallback?"

If they have a key:

```bash
ant auth login
```

(Interactive — pastes the key, stored in `~/.config/ant/`.)

If skipping, continue to step 4.

### 4. Install the Claude Code skills

```bash
ant skills install
```

This copies the bundled SKILL.md files into `~/.claude/skills/`. Six skills are installed: `ant-search`, `ant-extract`, `ant-research`, `ant-cli`, `ant-dynamic-search`, and this one (`ant-onboarding`).

### 5. Verify

```bash
ant search "hello world" --count 3 --json
```

Should return three results with titles, URLs, and snippets. If the ZhiPu key is set, results come from ZhiPu; otherwise from DuckDuckGo/Bing — either is success.

## Troubleshooting

- **`ant: command not found` after `go install`** — `$(go env GOPATH)/bin` isn't on PATH. Add it to the shell rc file.
- **`npx` postinstall fails to download** — check `https://github.com/islasola/ant-cli/releases` is reachable; corporate proxies sometimes block it. Fall back to path B or C.
- **`ant skills install` says permission denied** — `~/.claude/skills/` isn't writable. `chmod -R u+w ~/.claude` or pass `--path /custom/skills`.
- **`ant search` returns no results** — likely no API key AND DuckDuckGo/Bing rate-limited the host. Wait a minute and retry, or run `ant auth login`.

## See also

- [ant-cli](../ant-cli/SKILL.md) — overview of the search → extract → research workflow
- [ant-search](../ant-search/SKILL.md), [ant-extract](../ant-extract/SKILL.md), [ant-research](../ant-research/SKILL.md) — individual skills
