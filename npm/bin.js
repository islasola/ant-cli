#!/usr/bin/env node
// Runtime entry: spawn ./bin/ant with the same args, forward exit code.

const path = require("node:path");
const fs = require("node:fs");
const { spawnSync } = require("node:child_process");

const binName = process.platform === "win32" ? "ant.exe" : "ant";
const binPath = path.join(__dirname, "bin", binName);

if (!fs.existsSync(binPath)) {
  console.error(`[ant-cli] binary not found at ${binPath}`);
  console.error(`[ant-cli] try reinstalling: npm rebuild @islasola/ant-cli`);
  process.exit(1);
}

const result = spawnSync(binPath, process.argv.slice(2), {
  stdio: "inherit",
  windowsHide: true,
});

if (result.error) {
  console.error(`[ant-cli] failed to spawn: ${result.error.message}`);
  process.exit(1);
}

process.exit(result.status ?? 1);
