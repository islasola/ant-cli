# @islasola/ant-cli

Web search, content extraction, and AI-powered research from the command line. Returns JSON optimized for LLM consumption. Ships with six Claude Code skills.

## Install

```bash
npm install -g @islasola/ant-cli
# or run without installing:
npx @islasola/ant-cli search "your query" --json
```

The postinstall step downloads the matching prebuilt binary from the [GitHub Releases](https://github.com/islasola/ant-cli/releases) page and verifies its SHA256 checksum.

Supported: macOS (x64, arm64), Linux (x64, arm64), Windows (x64).

## Usage

```bash
# (Optional) authenticate with ZhiPu for higher-quality results
ant auth login

# Install Claude Code skills into ~/.claude/skills/
ant skills install

# Run
ant search "your query" --json
ant extract "https://example.com/article" --json
ant research "your topic" --json
```

See the full [README on GitHub](https://github.com/islasola/ant-cli#readme) for subcommands, options, and skill details.

## License

[MIT](https://github.com/islasola/ant-cli/blob/main/LICENSE).
