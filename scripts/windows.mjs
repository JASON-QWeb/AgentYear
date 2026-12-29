import { execFileSync } from "node:child_process";
import { copyFileSync, existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { build } from "esbuild";
import "./assets.mjs";

const native = process.platform === "win32";
const { version } = JSON.parse(readFileSync("package.json", "utf8"));
const out = "build/ui";
mkdirSync(out, { recursive: true });
mkdirSync("release", { recursive: true });
for (const file of ["index.html", "styles.css"]) copyFileSync("web/" + file, join(out, file));
copyFileSync(
  "node_modules/@fontsource-variable/inter/files/inter-latin-wght-normal.woff2",
  join(out, "inter.woff2"),
);
await build({
  entryPoints: ["web/main.tsx"],
  bundle: true,
  minify: true,
  jsx: "automatic",
  target: "chrome120",
  define: { "process.env.NODE_ENV": '"production"' },
  outfile: join(out, "annual.js"),
});
const env = {
  ...process.env,
  GOOS: "windows",
  GOARCH: "amd64",
  CGO_ENABLED: "1",
  CGO_CFLAGS: "-O2",
  CC: native ? "gcc" : "x86_64-w64-mingw32-gcc",
};
const run = (cmd, args) => execFileSync(cmd, args, { env, stdio: "inherit" });
const tags = "desktop,production,wv2runtime.browser,sqlite_omit_load_extension";
const licenses = ["LICENSE", "web/LobeIcons.LICENSE"];
const packages = JSON.parse(readFileSync("package-lock.json", "utf8")).packages;
const dirs = Object.keys(packages).filter((p) => p && !packages[p].dev);
writeFileSync(join(out, "LICENSES.txt"), readFileSync("LICENSE"));
const goDeps = execFileSync(
  "go",
  ["list", "-deps", "-tags", tags, "-f", "{{if .Module}}{{.Module.Dir}}{{end}}", "."],
  { env, encoding: "utf8" },
);
for (const dir of new Set([...dirs, ...goDeps.split(/\r?\n/)])) {
  if (!dir || dir === process.cwd()) continue;
  const path = ["LICENSE", "LICENSE.md", "LICENSE.txt", "LICENCE", "LICENSE-MIT"]
    .map((f) => join(dir, f))
    .find(existsSync);
  if (path) licenses.push(path);
}
writeFileSync(join(out, "LICENSES.txt"), licenses.map((p) => readFileSync(p, "utf8")).join("\n\n"));
if (!process.argv.includes("--assets-only")) {
  const resource = "agentyear_windows_amd64.syso";
  try {
    const rc = readFileSync("packaging/windows/app.rc", "utf8")
      .replaceAll("APP_VERSION_NUMBER", version.replaceAll(".", ",") + ",0")
      .replaceAll("APP_VERSION_STRING", JSON.stringify(version));
    writeFileSync("build/app.rc", rc);
    run(native ? "windres" : "x86_64-w64-mingw32-windres", [
      "-i",
      "build/app.rc",
      "-O",
      "coff",
      "-o",
      resource,
    ]);
    run("go", [
      "build",
      "-trimpath",
      "-buildvcs=false",
      "-tags",
      tags,
      "-ldflags=-s -w -H windowsgui -extldflags=-static",
      "-o",
      `release/AgentYear-${version}-windows-x64.exe`,
      ".",
    ]);
  } finally {
    rmSync(resource, { force: true });
  }
  run("makensis", [(native ? "/" : "-") + "DVERSION=" + version, "packaging/windows/setup.nsi"]);
}
