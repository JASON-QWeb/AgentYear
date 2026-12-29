import type { WrappedModel, WrappedHistory } from "./stats/history";
import { label, familyOf } from "./models";
import { buildWrappedReport } from "./stats/wrappedReport";

export interface Totals {
  Input: number;
  Output: number;
  Prompts: number;
}
export interface Year {
  Machines: Record<string, { Name: string; Local: boolean; Tokens: number; Prompts: number }>;
  Models: Record<string, Totals>;
  Sources: Record<string, boolean>;
  Prompts: [string, number, string, boolean][] | null;
  Settled: [string, number][] | null;
  Turns: [string, number, number][] | null;
  Tasks: [string, number, string, string][] | null;
  Spend: Record<string, number>;
  Daily: Record<string, number>;
  Since: number;
  Missing: number;
  Days: Record<string, boolean>;
}
export interface Snapshot {
  Years: Record<number, Year>;
  Issues: Record<string, number>;
  Files: number;
  Imported: number;
  Rows: number;
  Notice: string;
}
export function reportOf(data: Year, year: number) {
  const indices = new Map<string, number>();
  const thread = (key: string) => {
    const index = indices.get(key) ?? indices.size;
    indices.set(key, index);
    return index;
  };
  const models: WrappedModel[] = [];
  const lookup = new Map<string, number>();
  const model = (id: string) => {
    if (!id) return undefined;
    const index = lookup.get(id);
    if (index !== undefined) return index;
    const m = models.length;
    lookup.set(id, m);
    models.push({ name: label(id), family: familyOf(id) });
    return m;
  };
  const history: WrappedHistory = {
    models,
    threads: [],
    prompts: (data.Prompts ?? []).map(([key, at, id, phone]) => {
      const m = model(id);
      return {
        t: thread(key),
        at,
        f: familyOf(id),
        ...(m === undefined ? {} : { m }),
        ...(phone ? { phone: 1 as const } : {}),
      };
    }),
    turns: (data.Turns ?? []).map(([key, a, b]) => [thread(key), a, b]),
    settled: (data.Settled ?? []).map(([key, t]) => [thread(key), t]),
    tasks: (data.Tasks ?? []).map(([key, at, a, b]) => {
      const from = model(a),
        to = model(b);
      return {
        t: thread(key),
        at,
        ...(from === undefined ? {} : { from }),
        ...(to === undefined ? {} : { to }),
      };
    }),
    spend: {
      since: data.Since,
      items: Object.entries(data.Spend).map(([id, usd]) => ({
        t: thread("spend"),
        m: model(id)!,
        usd,
      })),
      byDay: Object.entries(data.Daily).map(([at, usd]) => [thread("spend"), Number(at), usd]),
    },
  };
  return buildWrappedReport(
    [{ ...history, threads: Array.from(indices.keys()) }],
    Intl.DateTimeFormat().resolvedOptions().timeZone,
    year,
  );
}
