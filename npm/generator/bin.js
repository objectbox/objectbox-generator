#!/usr/bin/env node

const { execFileSync } = require("child_process");
const path = require("path");
const fs = require("fs");

const PLATFORMS = {
  "linux-x64": "@objectbox/generator-linux-x64",
  "darwin-x64": "@objectbox/generator-darwin-universal",
  "darwin-arm64": "@objectbox/generator-darwin-universal",
  "win32-x64": "@objectbox/generator-win32-x64",
};

function getBinaryPath() {
  const platform = process.platform;
  const arch = process.arch;
  const key = `${platform}-${arch}`;

  const packageName = PLATFORMS[key];
  if (!packageName) {
    throw new Error(
      `Unsupported platform: ${platform}-${arch}. ` +
        `Supported platforms: ${Object.keys(PLATFORMS).join(", ")}`
    );
  }

  const binaryName =
    platform === "win32" ? "objectbox-generator.exe" : "objectbox-generator";

  try {
    const packagePath = require.resolve(`${packageName}/package.json`);
    const binPath = path.join(path.dirname(packagePath), "bin", binaryName);

    if (!fs.existsSync(binPath)) {
      throw new Error(`Binary not found at ${binPath}`);
    }

    return binPath;
  } catch (err) {
    throw new Error(
      `Could not find ${packageName}. ` +
        `Please ensure it is installed. You may need to reinstall @objectbox/generator. ` +
        `Original error: ${err.message}`
    );
  }
}

try {
  const binaryPath = getBinaryPath();
  const args = process.argv.slice(2);

  const result = execFileSync(binaryPath, args, {
    stdio: "inherit",
    env: process.env,
  });

  process.exit(0);
} catch (err) {
  if (err.status !== undefined) {
    process.exit(err.status);
  }
  console.error("Error:", err.message);
  process.exit(1);
}
