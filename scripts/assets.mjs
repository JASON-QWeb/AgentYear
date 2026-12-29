import { mkdirSync, readFileSync, writeFileSync } from "node:fs";

// Extract only the monochrome paths used by the native app. No icon requests at runtime.
const names = [
  "claudecode",
  "codex",
  "antigravity",
  "deepseek",
  "openai",
  "claude",
  "gemini",
  "kiro",
  "opencode",
  "muse",
  "pi",
  "cursor",
  "grok",
  "qwen",
  "minimax",
  "chatglm",
  "kimi",
  "xiaomimimo",
  "moonshot",
  "mistral",
  "meta",
  "stepfun",
  "doubao",
  "cohere",
  "hunyuan",
  "baidu",
  "nvidia",
  "github",
  "githubcopilot",
  "longcat",
  "gemma",
  "microsoft",
  "spark",
  "openrouter",
];
const symbol = readFileSync("assets/companions.svg", "utf8");
const icons = { companions: Array.from(symbol.matchAll(/<path d="([^"]+)"/g), (m) => m[1]) };
for (const name of names) {
  const svg = readFileSync("node_modules/@lobehub/icons-static-svg/icons/" + name + ".svg", "utf8");
  const paths = Array.from(svg.matchAll(/<path\b[^>]*?\sd="([^"]+)"/g), (m) => m[1]);
  if (!svg.includes('viewBox="0 0 24 24"') || !paths.length || /<g\b|transform=/.test(svg))
    throw new Error("Unsupported icon geometry: " + name);
  icons[name] = paths;
}
mkdirSync("build", { recursive: true });
writeFileSync("build/icons.json", JSON.stringify(icons));

// SVG images cannot request external styles or fonts inside the offline web view.
const font = readFileSync(
  "node_modules/@fontsource-variable/inter/files/inter-latin-wght-normal.woff2",
  "base64",
);
const sheet = readFileSync("web/styles.css", "utf8").replace(
  'url("inter.woff2")',
  `url("data:font/woff2;base64,${font}")`,
);
writeFileSync("build/exportStyles.json", JSON.stringify(sheet));
