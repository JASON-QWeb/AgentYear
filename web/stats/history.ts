export type WrappedFamily =
  | "claude"
  | "codex"
  | "gemini"
  | "cursor"
  | "grok"
  | "opencode"
  | "kiro"
  | "muse"
  | "deepseek"
  | "qwen"
  | "kimi"
  | "mimo"
  | "glm"
  | "minimax"
  | "other";
export interface WrappedModel {
  name: string;
  family: WrappedFamily;
}
export interface WrappedHistory {
  threads: string[];
  models: WrappedModel[];
  prompts: { t: number; at: number; f: WrappedFamily; m?: number; phone?: 1; untyped?: 1 }[];
  settled: [number, number][];
  turns: [number, number, number][];
  tasks: { t: number; at: number; from?: number; to?: number }[];
  fromThreads?: 1;
  spend?: {
    since: number;
    items: { t: number; m?: number; d?: string; usd: number }[];
    byDay: [number, number, number][];
  };
}
