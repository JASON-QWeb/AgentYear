import type { WrappedFamily } from "../stats/history";
import type { WrappedReport } from "../stats/wrappedReport";
import type { CSSProperties } from "react";

import { markFor } from "../icons";
import type { IconName } from "../models";
import type { Mark } from "./scene";

interface Family {
  readonly name: string;
  readonly logo: Mark | null;
  /** Its colour on a dark slide and on a light one. */
  readonly dark: string;
  readonly light: string;
}

function family(name: string, icon: IconName, dark: string, light: string): Family {
  return { name, logo: markFor(icon), dark, light };
}
const FAMILY: Record<WrappedFamily, Family> = {
  claude: family("Claude", "claude", "#F08A5D", "#D2582B"),
  codex: family("OpenAI", "openai", "#F4EFE6", "#10142A"),
  gemini: family("Gemini", "gemini", "#6EA0FF", "#2F5BFF"),
  deepseek: family("DeepSeek", "deepseek", "#8FB5FF", "#325AF6"),
  grok: family("Grok", "grok", "#DFEEFD", "#263649"),
  cursor: family("Grok Build", "grok", "#5CD6C0", "#0F766E"),
  opencode: family("OpenCode", "opencode", "#F2C14E", "#8A5A00"),
  kiro: family("Kiro", "kiro", "#B48CFF", "#7C3AED"),
  muse: family("Muse", "muse", "#FF8DB8", "#BE185D"),
  qwen: family("Qwen", "qwen", "#B398FF", "#5F39DA"),
  kimi: family("Kimi", "kimi", "#87C0FF", "#1640E6"),
  mimo: family("MiMo", "xiaomimimo", "#FFBE7C", "#B4511C"),
  glm: family("GLM", "chatglm", "#66CBF6", "#2347A5"),
  minimax: family("MiniMax", "minimax", "#FFA0A0", "#AF3D50"),
  other: { name: "", logo: null, dark: "#8A90A0", light: "#8A90A0" },
};

export const FAMILIES = Object.keys(FAMILY) as ReadonlyArray<WrappedFamily>;

type Families = NonNullable<WrappedReport["families"]>;
type Shares = NonNullable<Families[number]["shares"]>;

export const familyName = (family: WrappedFamily) => FAMILY[family].name;
export const familyLogo = (family: WrappedFamily) => FAMILY[family].logo;
export const familyColor = (family: WrappedFamily, dark: boolean) =>
  FAMILY[family][dark ? "dark" : "light"];

/** The families a chart shows enough of to need a name. */
export const shownFamilies = (families: Families) =>
  FAMILIES.filter((family) => families.some(({ shares }) => (shares?.[family] ?? 0) >= 0.01));

export const leadingFamily = (shares: Shares) =>
  FAMILIES.reduce((a, b) => ((shares[b] ?? 0) > (shares[a] ?? 0) ? b : a));

/** A family's logo in the colour and size of the text around it. */
export function Logo({
  family,
  style,
}: {
  readonly family: WrappedFamily;
  readonly style?: CSSProperties;
}) {
  const logo = familyLogo(family);
  if (!logo) return null;
  return (
    <svg
      viewBox={`${logo.x} ${logo.y} ${logo.w} ${logo.h}`}
      aria-hidden="true"
      fill="currentColor"
      style={{ width: "1em", height: "1em", flex: "none", ...style }}
    >
      {logo.paths.map(({ d, fillRule }) => (
        <path key={d} d={d} fillRule={fillRule} />
      ))}
    </svg>
  );
}
