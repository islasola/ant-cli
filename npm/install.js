#!/usr/bin/env node
// Postinstall: download the matching `ant` binary from GitHub Releases,
// verify SHA256, and extract into ./bin/.

const fs = require("node:fs");
const path = require("node:path");
const https = require("node:https");
const crypto = require("node:crypto");
const { execFileSync } = require("node:child_process");
const os = require("node:os");

const pkg = require("./package.json");
const VERSION = pkg.version;
const REPO = "islasola/ant-cli";

const PLATFORM_MAP = {
  darwin: "Darwin",
  linux: "Linux",
  win32: "Windows",
};

const ARCH_MAP = {
  x64: "x86_64",
  arm64: "arm64",
};

function assetName() {
  const goos = PLATFORM_MAP[process.platform];
  const arch = ARCH_MAP[process.arch];
  if (!goos || !arch) {
    throw new Error(
      `Unsupported platform: ${process.platform}/${process.arch}. ` +
        `Supported: darwin/x64, darwin/arm64, linux/x64, linux/arm64, win32/x64.`
    );
  }
  if (process.platform === "win32" && process.arch === "arm64") {
    throw new Error("Windows arm64 is not yet built. Use win32/x64 or another platform.");
  }
  const ext = process.platform === "win32" ? "zip" : "tar.gz";
  return { name: `ant_${goos}_${arch}.${ext}`, ext };
}

function downloadURL(asset) {
  return `https://github.com/${REPO}/releases/download/v${VERSION}/${asset}`;
}

function checksumsURL() {
  return `https://github.com/${REPO}/releases/download/v${VERSION}/checksums.txt`;
}

function fetch(url, dest) {
  return new Promise((resolve, reject) => {
    const file = dest ? fs.createWriteStream(dest) : null;
    const chunks = [];
    const req = https.get(url, { headers: { "User-Agent": `npm-${pkg.name}` } }, (res) => {
      if (res.statusCode >= 300 && res.statusCode < 400 && res.headers.location) {
        res.resume();
        return resolve(fetch(res.headers.location, dest));
      }
      if (res.statusCode !== 200) {
        res.resume();
        return reject(new Error(`HTTP ${res.statusCode} for ${url}`));
      }
      if (file) {
        res.pipe(file);
        file.on("finish", () => file.close(() => resolve(dest)));
        file.on("error", reject);
      } else {
        res.on("data", (c) => chunks.push(c));
        res.on("end", () => resolve(Buffer.concat(chunks).toString("utf8")));
      }
    });
    req.on("error", reject);
  });
}

function sha256(filePath) {
  const hash = crypto.createHash("sha256");
  hash.update(fs.readFileSync(filePath));
  return hash.digest("hex");
}

function findExpectedSum(checksums, assetName) {
  for (const line of checksums.split(/\r?\n/)) {
    const m = line.trim().match(/^([0-9a-f]+)\s+(.+)$/i);
    if (m && m[2] === assetName) return m[1].toLowerCase();
  }
  return null;
}

function extract(archivePath, destDir) {
  // `tar` ships with macOS, all modern Linux, and Windows 10+ (1803+).
  // It can read both .tar.gz and .zip with `-xf` and auto-detect.
  fs.mkdirSync(destDir, { recursive: true });
  execFileSync("tar", ["-xf", archivePath, "-C", destDir], { stdio: "inherit" });
}

async function main() {
  const { name, ext } = assetName();
  const url = downloadURL(name);
  const binDir = path.join(__dirname, "bin");
  const tmp = path.join(os.tmpdir(), `ant-cli-${process.pid}-${name}`);

  console.log(`[ant-cli] downloading ${name}`);

  await fetch(url, tmp);

  console.log(`[ant-cli] verifying checksum`);

  const checksums = await fetch(checksumsURL());
  const expected = findExpectedSum(checksums, name);
  if (!expected) {
    throw new Error(`Could not find ${name} in checksums.txt`);
  }
  const actual = sha256(tmp);
  if (actual !== expected) {
    fs.unlinkSync(tmp);
    throw new Error(`Checksum mismatch for ${name}: expected ${expected}, got ${actual}`);
  }

  console.log(`[ant-cli] extracting to ${binDir}`);

  if (fs.existsSync(binDir)) fs.rmSync(binDir, { recursive: true, force: true });
  extract(tmp, binDir);
  fs.unlinkSync(tmp);

  const binPath = path.join(binDir, process.platform === "win32" ? "ant.exe" : "ant");
  if (!fs.existsSync(binPath)) {
    throw new Error(`Extracted archive does not contain ${path.basename(binPath)}`);
  }
  if (process.platform !== "win32") {
    fs.chmodSync(binPath, 0o755);
  }

  console.log(`[ant-cli] installed ${binPath}`);
}

main().catch((err) => {
  console.error(`[ant-cli] postinstall failed: ${err.message}`);
  console.error(`[ant-cli] you can download the binary manually from`);
  console.error(`[ant-cli]   https://github.com/${REPO}/releases/tag/v${VERSION}`);
  process.exit(1);
});
