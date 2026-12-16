#!/usr/bin/env node
"use strict";

const crypto = require("crypto");
const fs = require("fs");
const https = require("https");
const os = require("os");
const path = require("path");
const { execFileSync } = require("child_process");

const pkg = require("./package.json");
const REPO = process.env.AKEYLESS_INJECT_REPO || "akeyless-community/akeyless-container-injector";
const VERSION = process.env.AKEYLESS_INJECT_VERSION || pkg.version;
const VERSION_NO_V = VERSION.replace(/^v/, "");
const TAG = `v${VERSION_NO_V}`;

const PLATFORM_MAP = {
  darwin: "darwin",
  linux: "linux",
  win32: "windows",
};

const ARCH_MAP = {
  x64: "amd64",
  arm64: "arm64",
};

const goOs = PLATFORM_MAP[process.platform];
const goArch = ARCH_MAP[process.arch];

if (!goOs || !goArch) {
  console.error(`Unsupported platform/arch: ${process.platform}/${process.arch}`);
  process.exit(1);
}

const ext = goOs === "windows" ? "zip" : "tar.gz";
const archiveName = `akeyless-inject_${VERSION_NO_V}_${goOs}_${goArch}.${ext}`;
const baseUrl =
  process.env.AKEYLESS_INJECT_ARCHIVE_BASE_URL ||
  `https://github.com/${REPO}/releases/download/${TAG}`;

const vendorDir = path.join(__dirname, "vendor");
const binName = goOs === "windows" ? "akeyless-inject.exe" : "akeyless-inject";
const destBin = path.join(vendorDir, binName);

function download(url, destPath) {
  return new Promise((resolve, reject) => {
    const req = https.get(url, (res) => {
      if (res.statusCode >= 300 && res.statusCode < 400 && res.headers.location) {
        res.resume();
        return download(res.headers.location, destPath).then(resolve, reject);
      }
      if (res.statusCode !== 200) {
        res.resume();
        return reject(new Error(`HTTP ${res.statusCode} downloading ${url}`));
      }
      const file = fs.createWriteStream(destPath);
      res.pipe(file);
      file.on("finish", () => file.close(resolve));
      file.on("error", reject);
    });
    req.on("error", reject);
  });
}

function sha256File(filePath) {
  const hash = crypto.createHash("sha256");
  hash.update(fs.readFileSync(filePath));
  return hash.digest("hex");
}

async function main() {
  const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "akeyless-inject-"));
  try {
    const archivePath = path.join(tmpDir, archiveName);
    const checksumsPath = path.join(tmpDir, "checksums.txt");

    console.log(`Downloading ${archiveName}...`);
    await download(`${baseUrl}/${archiveName}`, archivePath);
    await download(`${baseUrl}/checksums.txt`, checksumsPath);

    const checksums = fs.readFileSync(checksumsPath, "utf8").split(/\r?\n/);
    const line = checksums.find((l) => l.trim().endsWith(` ${archiveName}`));
    if (!line) {
      throw new Error(`Checksum entry for ${archiveName} not found in checksums.txt`);
    }
    const expectedSha = line.trim().split(/\s+/)[0];
    const actualSha = sha256File(archivePath);
    if (expectedSha !== actualSha) {
      throw new Error(`Checksum mismatch for ${archiveName}: expected ${expectedSha}, got ${actualSha}`);
    }

    fs.mkdirSync(vendorDir, { recursive: true });
    if (ext === "tar.gz") {
      execFileSync("tar", ["-xzf", archivePath, "-C", vendorDir, binName]);
      fs.chmodSync(destBin, 0o755);
    } else {
      execFileSync("powershell", [
        "-NoProfile",
        "-Command",
        `Expand-Archive -Path '${archivePath}' -DestinationPath '${vendorDir}' -Force`,
      ]);
    }
    console.log(`Installed akeyless-inject (${TAG}) to ${destBin}`);
  } finally {
    fs.rmSync(tmpDir, { recursive: true, force: true });
  }
}

main().catch((err) => {
  console.error(`akeyless-inject postinstall failed: ${err.message}`);
  process.exit(1);
});
