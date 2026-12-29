import type { Totals } from "./report.ts";
import type { WrappedFamily } from "./stats/history.ts";
import type icons from "../build/icons.json";

import { language, tr, units } from "./locale.ts";
export const title = () => tr("你和Agent的年度回顾", "Your Year with Agents");
export const count = (n: number) => n.toLocaleString(language);
export function compact(n: number) {
  if (language === "en")
    return n.toLocaleString("en-US", { notation: "compact", maximumFractionDigits: 2 });
  if (n >= 1e8) return (n / 1e8).toFixed(2).replace(/\.?0+$/, "") + " 亿";
  if (n >= 1e4) return (n / 1e4).toFixed(2).replace(/\.?0+$/, "") + " 万";
  return count(n);
}
export type IconName = keyof typeof icons;
const prefixes: Record<string, IconName> = {
  gpt: "openai",
  chatgpt: "openai",
  o1: "openai",
  o3: "openai",
  o4: "openai",
  gptoss: "openai",
  gptchat: "openai",
  codex: "codex",
  claude: "claude",
  sonnet: "claude",
  opus: "claude",
  haiku: "claude",
  fable: "claude",
  gemini: "gemini",
  gemma: "gemma",
  deepseek: "deepseek",
  mimo: "xiaomimimo",
  kimi: "kimi",
  moonshot: "moonshot",
  qwen: "qwen",
  glm: "chatglm",
  grok: "grok",
  minimax: "minimax",
  cursor: "grok",
  composer: "grok",
  kiro: "kiro",
  opencode: "opencode",
  muse: "muse",
  copilot: "githubcopilot",
  mistral: "mistral",
  codestral: "mistral",
  devstral: "mistral",
  llama: "meta",
  step: "stepfun",
  doubao: "doubao",
  seed: "doubao",
  command: "cohere",
  hunyuan: "hunyuan",
  ernie: "baidu",
  nemotron: "nvidia",
  phi: "microsoft",
  longcat: "longcat",
  spark: "spark",
};
export function modelIcon(id: string): IconName | null {
  if (id.split("-").includes("codex")) return "codex";
  const key = id.split(/[._-]/)[0] ?? "";
  return Object.hasOwn(prefixes, key) ? prefixes[key]! : null;
}
const families: Partial<Record<IconName, WrappedFamily>> = {
  claude: "claude",
  openai: "codex",
  codex: "codex",
  gemini: "gemini",
  grok: "grok",
  opencode: "opencode",
  kiro: "kiro",
  muse: "muse",
  deepseek: "deepseek",
  qwen: "qwen",
  kimi: "kimi",
  moonshot: "kimi",
  xiaomimimo: "mimo",
  chatglm: "glm",
  minimax: "minimax",
};
export function familyOf(id: string): WrappedFamily {
  if (/^(cursor|composer)([._-]|$)/.test(id)) return "cursor";
  const key = modelIcon(id);
  return key ? (families[key] ?? "other") : "other";
}
export function label(id: string) {
  const pretty: Record<string, string> = {
    gpt: "GPT",
    glm: "GLM",
    mimo: "MiMo",
    deepseek: "DeepSeek",
    opencode: "OpenCode",
    minimax: "MiniMax",
    cursor: "Grok Build",
  };
  return id
    .split("-")
    .map(
      (k, index) =>
        pretty[k] ??
        (index === 1 && id.startsWith("gpt-") ? "-" + k : k.replace(/^./, (s) => s.toUpperCase())),
    )
    .join(" ")
    .replace("GPT -", "GPT-");
}
export function ranking(models: Record<string, Totals>) {
  return Object.entries(models)
    .map(([id, t]) => ({
      name: id ? label(id) : tr("其他模型", "Other models"),
      id,
      ...t,
      tokens: t.Input + t.Output,
    }))
    .sort((a, b) => b.tokens - a.tokens || b.Prompts - a.Prompts || a.id.localeCompare(b.id, "en"));
}
export type Rank = ReturnType<typeof ranking>;
export function leader(rows: Rank) {
  const byTokens = rows.some((row) => row.tokens > 0);
  const best = rows.find((row) => row.id && (byTokens ? row.tokens > 0 : row.Prompts > 0));
  if (!best) return null;
  return {
    name: best.name,
    icon: modelIcon(best.id),
    family: familyOf(best.id),
    usage: byTokens
      ? compact(best.tokens) + tr(" 个 Token", " tokens")
      : units(best.Prompts, "条提示词", "prompt"),
    byTokens,
  };
}
export type Leader = ReturnType<typeof leader>;
