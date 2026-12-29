#!/usr/bin/env node
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import {
  lstatSync,
  mkdirSync,
  mkdtempSync,
  readFileSync,
  realpathSync,
  renameSync,
  rmdirSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { homedir, release, tmpdir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

const pkg = JSON.parse(readFileSync(new URL("./package.json", import.meta.url), "utf8"));
const app = "Agent年度回顾.app";
const { version, dmg, setup, exe } = pkg.agentyear;
const base = `https://github.com/JASON-QWeb/AgentYear/releases/download/v${version}`;
const sha256 = (data) => createHash("sha256").update(data).digest("hex");
const run = (cmd, args) => execFileSync(cmd, args, { encoding: "utf8", windowsHide: true }).trim();

export function platformFile(platform, arch, osRelease) {
  if (platform === "darwin" && ["arm64", "x64"].includes(arch) && parseInt(osRelease, 10) >= 23) {
    return { name: `AgentYear-${version}-universal.dmg`, hash: dmg };
  }
  if (platform === "win32" && arch === "x64" && parseInt(osRelease, 10) >= 10) {
    return { name: `AgentYear-${version}-windows-x64-setup.exe`, hash: setup };
  }
  throw new Error("AgentYear requires macOS 14+ (Apple Silicon or Intel) or Windows 10/11 x64.");
}

export async function download(file, directory) {
  const url = `${base}/${file.name}`;
  const response = await fetch(url, { signal: AbortSignal.timeout(120000) });
  if (!response.ok || !response.url.startsWith("https://")) {
    throw new Error(`Download failed (${response.status}) from ${url}`);
  }
  const bytes = Buffer.from(await response.arrayBuffer());
  if (sha256(bytes) !== file.hash) throw new Error("SHA-256 mismatch. Installation cancelled.");
  const path = join(directory, file.name);
  writeFileSync(path, bytes, { flag: "wx", mode: 0o600 });
  return path;
}

function verifyMac(path) {
  run("/usr/bin/codesign", [
    "--verify",
    "--strict",
    "--deep",
    "--all-architectures",
    '-R=anchor apple generic and identifier "app.agentyear.mac" and certificate leaf[subject.OU] = "3YB99FK2X3"',
    path,
  ]);
  return run("/usr/bin/plutil", [
    "-extract",
    "CFBundleShortVersionString",
    "raw",
    join(path, "Contents/Info.plist"),
  ]);
}

export function installMac(image, directory) {
  mkdirSync(directory, { recursive: true });
  const dest = join(directory, app);
  const existing = lstatSync(dest, { throwIfNoEntry: false });
  if (existing) {
    if (!existing.isDirectory()) throw new Error(`Cannot replace ${dest}`);
    const current = verifyMac(dest);
    if (current.localeCompare(version, "en", { numeric: true }) >= 0) return dest;
  }

  // Stage on the destination volume, preserving the previous copy until verification succeeds.
  const stage = mkdtempSync(join(directory, ".agentyear-"));
  const copy = join(stage, app);
  const backup = join(stage, "previous.app");
  let keepBackup = false;
  try {
    const mount = mkdtempSync(join(tmpdir(), "agentyear-dmg-"));
    try {
      run("/usr/bin/hdiutil", [
        "attach",
        "-quiet",
        "-readonly",
        "-nobrowse",
        "-noautoopen",
        "-mountpoint",
        mount,
        image,
      ]);
      try {
        run("/usr/bin/ditto", [join(mount, app), copy]);
      } finally {
        run("/usr/bin/hdiutil", ["detach", "-quiet", mount]);
      }
    } finally {
      // Never recursively delete a potentially mounted volume.
      try {
        rmdirSync(mount);
      } catch {}
    }
    if (verifyMac(copy) !== version) throw new Error("Unexpected app version.");
    run("/usr/sbin/spctl", ["--assess", "--type", "execute", copy]);
    if (existing) renameSync(dest, backup);
    try {
      renameSync(copy, dest);
    } catch (error) {
      if (existing) {
        keepBackup = true;
        renameSync(backup, dest);
        keepBackup = false;
      }
      throw error;
    }
    return dest;
  } finally {
    if (keepBackup) console.error(`Previous installation saved at ${backup}`);
    else rmSync(stage, { recursive: true, force: true });
  }
}

export function installWindows(installer, localAppData) {
  if (!localAppData) throw new Error("LOCALAPPDATA is not set.");
  const dest = join(localAppData, "Programs", "AgentYear", "AgentYear.exe");
  if (lstatSync(dest, { throwIfNoEntry: false }) && sha256(readFileSync(dest)) === exe) return dest;
  run(installer, ["/S"]);
  if (sha256(readFileSync(dest)) !== exe)
    throw new Error("Installed application failed verification.");
  return dest;
}

async function main(args) {
  if (args.length === 1 && ["-v", "--version"].includes(args[0])) return console.log(pkg.version);
  if (args.length === 1 && ["-h", "--help"].includes(args[0])) {
    return console.log(`npx ${pkg.name} installs AgentYear ${version} for the current user.
macOS: ~/Applications/${app}
Windows: Start menu → AgentYear
Use --version to print the installer version.`);
  }
  if (args.length) throw new Error(`Usage: npx ${pkg.name} [--help | --version]`);
  const file = platformFile(process.platform, process.arch, release());
  const temp = mkdtempSync(join(tmpdir(), "agentyear-"));
  try {
    console.log(`Downloading and verifying AgentYear ${version}…`);
    const path = await download(file, temp);
    const dest =
      process.platform === "darwin"
        ? installMac(path, join(homedir(), "Applications"))
        : installWindows(path, process.env.LOCALAPPDATA);
    console.log(`AgentYear installed: ${dest}`);
  } finally {
    rmSync(temp, { recursive: true, force: true });
  }
}

if (
  process.argv[1] &&
  process.argv[1] !== "-" &&
  fileURLToPath(import.meta.url) === realpathSync(process.argv[1])
) {
  main(process.argv.slice(2)).catch((error) => {
    console.error(`AgentYear: ${error.message}`);
    process.exitCode = 1;
  });
}
