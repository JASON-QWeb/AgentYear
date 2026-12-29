import assert from "node:assert/strict";
import { execFileSync } from "node:child_process";
import {
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  symlinkSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { download, installMac, platformFile } from "../packaging/npm/install.mjs";

const cli = fileURLToPath(new URL("../packaging/npm/install.mjs", import.meta.url));
const pkg = JSON.parse(readFileSync(new URL("../packaging/npm/package.json", import.meta.url)));

function sandbox(t) {
  const dir = mkdtempSync(join(tmpdir(), "agentyear test-"));
  t.after(() => rmSync(dir, { recursive: true, force: true }));
  return dir;
}

test("selects the universal DMG or Windows setup, never the portable build", () => {
  const mac = platformFile("darwin", "arm64", "23.0.0");
  assert.deepEqual(mac, platformFile("darwin", "x64", "25.0.0"));
  assert.equal(mac.name, `AgentYear-${pkg.agentyear.version}-universal.dmg`);
  const win = platformFile("win32", "x64", "10.0.26100");
  assert.equal(win.name, `AgentYear-${pkg.agentyear.version}-windows-x64-setup.exe`);
  for (const hash of [mac.hash, win.hash, pkg.agentyear.exe]) assert.match(hash, /^[0-9a-f]{64}$/);
  for (const args of [
    ["linux", "x64", "6"],
    ["win32", "ia32", "10"],
    ["darwin", "x64", "22.5"],
  ]) {
    assert.throws(() => platformFile(...args), /requires/);
  }
});

test(
  "npx-style executable link handles version and help without installing",
  { skip: process.platform === "win32" },
  (t) => {
    const link = join(sandbox(t), "agentyear");
    symlinkSync(cli, link);
    assert.equal(execFileSync(link, ["--version"], { encoding: "utf8" }).trim(), pkg.version);
    assert.match(execFileSync(link, ["--help"], { encoding: "utf8" }), /Applications/);
  },
);

test("rejects incorrect downloads before creating an installer", async (t) => {
  const dir = sandbox(t);
  const file = platformFile("win32", "x64", "10");
  t.mock.method(globalThis, "fetch", async (url) => ({
    url,
    ok: true,
    arrayBuffer: async () => Buffer.from("invalid"),
  }));
  await assert.rejects(download(file, dir), /SHA-256 mismatch/);
  assert.deepEqual(readdirSync(dir), []);
});

test(
  "an existing unrelated application is never replaced",
  { skip: process.platform !== "darwin" },
  (t) => {
    const dir = sandbox(t);
    const target = join(dir, "Agent年度回顾.app");
    mkdirSync(target);
    writeFileSync(join(target, "data"), "keep");
    assert.throws(() => installMac("unused", dir));
    assert.equal(readFileSync(join(target, "data"), "utf8"), "keep");
  },
);
