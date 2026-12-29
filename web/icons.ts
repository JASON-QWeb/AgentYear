import paths from "../build/icons.json";
import type { IconName } from "./models";
import type { Mark } from "./story/scene";

export function markFor(name: IconName | null): Mark {
  if (!name) return annualMark;
  return { x: 0, y: 0, w: 24, h: 24, paths: paths[name].map((d) => ({ d, fillRule: "evenodd" })) };
}

// Fallback for logs without a public model name.
const annualMark: Mark = {
  x: 6,
  y: 59,
  w: 244,
  h: 139,
  paths: paths.companions.map((d) => ({ d, fillRule: "evenodd" })),
};

// Crop only the whitespace, so the reflection touches the waterline.
export const coverMarks = [
  { name: "Claude Code", viewBox: "0 5 24 15", path: paths.claudecode[0] },
  { name: "Codex", viewBox: "0 0 24 24", path: paths.codex[0] },
  { name: "Antigravity", viewBox: "0 1 24 22.11", path: paths.antigravity[0] },
  { name: "DeepSeek", viewBox: "0 3 24 17.66", path: paths.deepseek[0] },
];
