import { initLanguage, initial, changeLanguage } from "./language";
import { preference, tr, units, translateMessage } from "./locale";
import { Component, type ReactNode, useEffect, useState } from "react";
import { createRoot } from "react-dom/client";
import { GTProvider, initializeGT } from "gt-react";

import { NameDevices, type DeviceNames, type NameRequest } from "./NameDevices";
import { exportImages, imageBase64 } from "./exportImages";
import { canvasPng } from "./story/scene";
import { StarPrompt, type ImageAction } from "./StarPrompt";
import { MachineArt } from "./story/machineArt";
import { WRAPPED_CSS } from "./story/styles";
import { WrappedStory } from "./story/WrappedStory";
import type { WrappedReport } from "./stats/wrappedReport";
import {
  Languages,
  ArrowRight,
  ArrowUpFromLine,
  ArrowDownToLine,
  ChevronLeft,
  ChevronRight,
  Pause,
  Play,
  RotateCw,
  FolderPlus,
  X,
  Check,
  Info,
  Download,
  FileArchive,
  ChevronDown,
} from "lucide-react";
import zh from "./zh.json";
import { coverMarks, markFor } from "./icons";
import { title, count, compact, leader, ranking, type Rank } from "./models";
import { reportOf, type Year, type Snapshot } from "./report";

type Progress = { done: number; total: number };
type State =
  | Snapshot
  | Progress
  | NameRequest
  | { error: string }
  | { starPrompt: ImageAction }
  | { imageExport: "saved" | "cancelled" | "failed" };
declare global {
  interface Window {
    go?: {
      main: {
        Desktop: {
          SystemLanguage: () => Promise<string>;
          SetLanguage: (language: string) => Promise<void>;
          Command: (action: string, year: number, png: string, names: DeviceNames) => Promise<void>;
        };
      };
    };
    webkit: { messageHandlers: { annual: { postMessage: (x: object) => void } } };
    update: (state: State) => void;
  }
}
function send(action: string, extra: { year?: number; png?: string; names?: DeviceNames } = {}) {
  if (window.go) {
    void window.go.main.Desktop.Command(
      action,
      extra.year ?? 0,
      extra.png ?? "",
      extra.names ?? {},
    ).catch(() =>
      window.update(
        action === "saveAll"
          ? { imageExport: "failed" }
          : { error: "操作未完成，请检查文件名和访问权限。" },
      ),
    );
    return;
  }
  window.webkit.messageHandlers.annual.postMessage({ action, ...extra });
}
const names: Record<string, string> = {
  desktop: "本地工作台",
  t3: "T3 Code",
  codex: "Codex",
  claude: "Claude Code",
  agy: "Antigravity",
  gemini: "Gemini CLI",
  deepseek: "DeepSeek",
  opencode: "OpenCode",
  copilot: "GitHub Copilot",
  cursor: "Grok Build",
  cursor_csv: "Grok Build 用量表",
  vscode: "VS Code 对话",
  cline: "Cline",
  roo: "Roo Code",
  kilo: "Kilo Code",
  pi: "Pi",
  grok: "Grok Build CLI",
  muse: "Muse Code",
  kiro: "Kiro",
  fx: "fx",
  continue: "Continue",
  qwen: "Qwen",
  kimi: "Kimi",
  orca_codex: "Orca · Codex",
  orca_claude: "Orca · Claude Code",
  qoder: "Qoder",
  codebuddy: "CodeBuddy",
  zcode: "ZCode",
  droid: "Factory Droid",
  openclaw: "OpenClaw",
};
const draw = crypto.getRandomValues(new Uint32Array(1))[0]!;
const coverMark = coverMarks[draw % coverMarks.length]!;
const mark = (
  <svg
    className="cover-logo"
    viewBox={coverMark.viewBox}
    fill="currentColor"
    role="img"
    aria-label={coverMark.name}
  >
    <path fillRule="evenodd" d={coverMark.path} />
  </svg>
);
async function transfer(blob: Blob, action: ImageAction, year: number) {
  send(action, { year, png: await imageBase64(blob) });
}
const maximum = (rows: Rank) => Math.max(1, ...chartRows(rows).map((r) => r.tokens));
const colors = ["#7EF1BE", "#FFD02E", "#A69DFF", "#F08A5D", "#8FD3FF", "#D2D9D7"];
function chartRows(rows: Rank) {
  const list = rows.filter((r) => r.tokens > 0);
  if (list.length <= 6) return list;
  return [
    ...list.slice(0, 5),
    {
      ...list[5]!,
      name: tr("其余模型", "All others"),
      tokens: list.slice(5).reduce((a, b) => a + b.tokens, 0),
    },
  ];
}
function chartPng(rows: Rank, year: number, total: number) {
  const maxTokens = maximum(rows);
  const c = document.createElement("canvas");
  c.width = 2000;
  c.height = 1300;
  const ctx = c.getContext("2d")!;
  ctx.fillStyle = "#082A20";
  ctx.fillRect(0, 0, c.width, c.height);
  const text = (
    s: string,
    x: number,
    y: number,
    size: number,
    color: string,
    w = 1750,
    align: CanvasTextAlign = "left",
  ) => {
    ctx.font = "650 " + size + "px 'Inter Variable', sans-serif";
    ctx.textAlign = align;
    ctx.fillStyle = color;
    ctx.fillText(s, x, y, w);
  };
  const icon = markFor(leader(rows)?.icon ?? null);
  ctx.save();
  ctx.translate(104, 82);
  const scale = 58 / Math.max(icon.w, icon.h);
  ctx.scale(scale, scale);
  ctx.translate(-icon.x, (58 / scale - icon.h) / 2 - icon.y);
  ctx.fillStyle = "#F7F3E8";
  for (const path of icon.paths) ctx.fill(new Path2D(path.d), path.fillRule);
  ctx.restore();
  text(title() + "    /    " + year, 181, 126, 44, "#F7F3E8");
  text(compact(total) + tr(" 个 Token。", " tokens."), 94, 330, 150, colors[0]!);
  chartRows(rows).forEach((r, i) => {
    const y = 485 + i * 130;
    text(r.name, 105, y, 43, "#F7F3E8", 575);
    ctx.fillStyle = colors[i]!;
    ctx.fillRect(740, y - 38, Math.max(4, (720 * r.tokens) / maxTokens), 42);
    text(count(r.tokens), 1890, y, 42, "#F7F3E8", 390, "right");
  });
  return canvasPng(c);
}

function ModelChart({ rows, total }: { rows: Rank; total: number }) {
  const maxTokens = maximum(rows);
  return (
    <>
      <h2>
        {tr("这一年，你用了 ", "This year, you used ")}
        <strong>
          {compact(total)}
          {tr(" 个 Token。", " tokens.")}
        </strong>
      </h2>
      <div className="bars">
        {chartRows(rows).map((r, i) => (
          <div className="barrow" key={r.id}>
            <span>{r.name}</span>
            <div>
              <i
                style={{
                  width: (100 * r.tokens) / maxTokens + "%",
                  background: colors[i],
                  animationDelay: i * 85 + "ms",
                }}
              />
            </div>
            <b>{count(r.tokens)}</b>
          </div>
        ))}
      </div>
    </>
  );
}

function Computers({
  machines,
  anonymous = false,
}: {
  machines: Year["Machines"];
  anonymous?: boolean;
}) {
  const entries = Object.entries(machines);
  const unit =
    entries.every(([, m]) => m.Tokens) || !entries.every(([, m]) => m.Prompts)
      ? "Tokens"
      : "Prompts";
  const sorted = entries.toSorted(
    ([a, x], [b, y]) => y[unit] - x[unit] || y.Prompts - x.Prompts || a.localeCompare(b),
  );
  const items =
    sorted.length <= 4
      ? sorted
      : [
          ...sorted.slice(0, 3),
          [
            "others",
            {
              Name: tr(
                "其他 " + count(sorted.length - 3) + " 台",
                count(sorted.length - 3) + " more",
              ),
              Local: false,
              Tokens: sorted.slice(3).reduce((n, [, m]) => n + m.Tokens, 0),
              Prompts: sorted.slice(3).reduce((n, [, m]) => n + m.Prompts, 0),
            },
          ] as const,
        ];
  const sums = { Tokens: 0, Prompts: 0 };
  for (const [, m] of entries) {
    sums.Tokens += m.Tokens;
    sums.Prompts += m.Prompts;
  }
  return (
    <>
      {!anonymous && <style>{WRAPPED_CSS}</style>}
      <h2>
        {tr("这一年，你和 Agent 在 ", "You worked with agents on ")}
        <strong>{units(entries.length, "台电脑", "computer")}</strong>
        {tr(" 上相遇。", ".")}
      </h2>
      <div className="computers">
        {items.map(([id, m], i) => {
          const kind = m.Name.startsWith("MacBook")
            ? "laptop"
            : m.Name === "Mac mini"
              ? "mac-mini"
              : m.Name === "Mac Studio"
                ? "mac-studio"
                : "desktop";
          const by = m[unit] ? unit : "Prompts";
          const share = m[by] / sums[by];
          const same = items.filter(([, v]) => v.Name === m.Name && !v.Local);
          const suffix = m.Local
            ? tr("（本机）", " (this device)")
            : same.length > 1
              ? " " + (same.findIndex(([k]) => k === id) + 1)
              : "";
          return (
            <div className="computer hz-fade" key={id}>
              <MachineArt kind={kind} lit={share} height={320} delay={300 + i * 100} />
              <span>
                {anonymous && !(sorted.length > 4 && i === 3)
                  ? tr(`电脑 ${i + 1}`, `Computer ${i + 1}`)
                  : m.Name + suffix}
              </span>
              <b>
                {compact(m[by])}
                {by === "Tokens" ? tr(" 个 Token", " tokens") : tr(" 条提示词", " prompts")}
              </b>
            </div>
          );
        })}
      </div>
    </>
  );
}

function IntroSlide({
  id,
  children,
  save,
  batchButton,
  previous,
  close,
  next,
}: {
  id: "models" | "machines";
  children: ReactNode;
  save?: () => void;
  batchButton?: ReactNode;
  previous?: () => void;
  close: () => void;
  next: (() => void) | undefined;
}) {
  const back = previous ?? close;
  const [pause, setPause] = useState(() => matchMedia("(prefers-reduced-motion: reduce)").matches);
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      if (e.key === "Escape") close();
      if (e.key === "ArrowLeft") back();
      if (e.key === "ArrowRight") next?.();
      if (e.key === " " && !(e.target instanceof HTMLButtonElement)) {
        e.preventDefault();
        setPause((p) => !p);
      }
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [back, next, close]);
  return (
    <section className="modelSlide" data-slide={id}>
      {children}
      <nav>
        <button onClick={back}>
          <ChevronLeft />
          {tr("返回", "Back")}
        </button>
        {next && (
          <button onClick={() => setPause(!pause)}>
            <i
              className="timer"
              onAnimationEnd={next}
              style={{ animationPlayState: pause ? "paused" : "running" }}
            />
            {pause ? <Play /> : <Pause />}
            {pause ? tr("播放", "Play") : tr("暂停", "Pause")}
          </button>
        )}
        {save && (
          <button
            onClick={() => {
              setPause(true);
              save();
            }}
          >
            <Download />
            {tr("保存", "Save")}
          </button>
        )}
        {!next && batchButton}
        {previous && (
          <button onClick={close}>
            <X />
            {tr("关闭", "Close")}
          </button>
        )}
        {next && (
          <button onClick={next}>
            {tr("下一页", "Next")}
            <ChevronRight />
          </button>
        )}
      </nav>
    </section>
  );
}
class Boundary extends Component<{ children: ReactNode; backup: ReactNode }, { failed: boolean }> {
  override state = { failed: false };
  static getDerivedStateFromError() {
    return { failed: true };
  }
  override render() {
    return this.state.failed ? this.props.backup : this.props.children;
  }
}
function Details({
  data,
  rows,
  y,
  issues,
  close,
}: {
  data: Snapshot;
  rows: Rank;
  y: Year | undefined;
  issues: string[];
  close: () => void;
}) {
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      if (e.key === "Escape") close();
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, [close]);
  return (
    <div className="scrim" onClick={close}>
      <div
        role="dialog"
        aria-label={tr("数据明细", "Data details")}
        className="sheet"
        onClick={(e) => e.stopPropagation()}
      >
        <header>
          <h2>{tr("数据明细", "Data details")}</h2>
          <button aria-label={tr("关闭", "Close")} onClick={close}>
            <X />
          </button>
        </header>
        <div className="scroll">
          <p>
            {tr(
              "已在本机读取 " +
                count(data.Files) +
                " 个文件" +
                (data.Imported ? "，另导入 " + count(data.Imported) + " 个文件" : "") +
                "。原始对话只在本机处理。",
              "Read " +
                units(data.Files, "个文件", "local file") +
                (data.Imported ? " and imported " + units(data.Imported, "个文件", "file") : "") +
                ". Conversations stay on this computer.",
            )}
          </p>
          {y && (
            <p>
              {tr("已识别的来源包括 ", "Sources: ")}
              {Object.keys(y.Sources)
                .map((k) => translateMessage(names[k] ?? k))
                .join(tr("、", ", "))}
              {tr("。", ".")}
            </p>
          )}
          {issues.length > 0 && (
            <section className="issues">
              <b>{tr("生成前提醒", "Before you start")}</b>
              {issues.map((i) => (
                <p key={i}>{i}</p>
              ))}
            </section>
          )}
          {rows.length > 0 && (
            <table>
              <thead>
                <tr>
                  <th>{tr("模型", "Model")}</th>
                  <th>{tr("提示词", "Prompts")}</th>
                  <th>{tr("输入 Token", "Input tokens")}</th>
                  <th>{tr("输出 Token", "Output tokens")}</th>
                </tr>
              </thead>
              <tbody>
                {rows.map((r) => (
                  <tr key={r.id}>
                    <td>{r.name}</td>
                    <td>{r.Prompts ? count(r.Prompts) : "—"}</td>
                    <td>{r.tokens ? count(r.Input) : "—"}</td>
                    <td>{r.tokens ? count(r.Output) : "—"}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
          <h3>{tr("在另一台电脑上合并", "Combine computers")}</h3>
          <p>
            {tr(
              "导出 CSV 后，在另一台电脑上打开本应用并导入。重复记录只计一次。退出前请重新导出以保留合并结果。",
              "Export a CSV and import it on another computer. Duplicates count once. Export again before quitting to keep the merged records.",
            )}
          </p>
          <p>
            {tr(
              "CSV 含时间、来源、模型、用量、电脑名称及匿名标识，不含对话正文、标题和项目路径。补填的名称会保存在本机并随新 CSV 导出。",
              "CSV files include timestamps, sources, models, usage, computer names and anonymous IDs. They omit message text, titles and project paths. Names you enter are saved locally and included in new exports.",
            )}
          </p>
          <h3>{tr("可读取的本地记录", "Supported local records")}</h3>
          <p>
            {Object.values(names).map(translateMessage).join(tr("、", ", "))}
            {tr(
              "。Orca 和编辑器复用的命令行记录按原始来源显示。",
              ". Shared CLI history appears under the original agent.",
            )}
          </p>
          <p>
            {tr(
              "仅读取可识别的本地记录。没有用量时只计提示词。可添加自定义日志或 DeepSeek 对话所在目录，也可导入 Grok Build 用量 CSV。",
              "Only recognizable local history is counted. Missing usage counts toward prompts only. Add a custom log folder or a DeepSeek export folder, or import a Grok Build usage CSV.",
            )}
          </p>
        </div>
        <footer>
          <button
            onClick={() => {
              close();
              send("folder");
            }}
          >
            <FolderPlus />
            {tr("添加目录", "Add folder")}
          </button>
          {data.Imported > 0 && (
            <button
              onClick={() => {
                close();
                send("clear");
              }}
            >
              {tr("移除导入", "Remove imports")}
            </button>
          )}
          <button className="solid" onClick={close}>
            {tr("完成", "Done")}
          </button>
        </footer>
      </div>
    </div>
  );
}
const currentYear = Number(new Intl.DateTimeFormat("en", { year: "numeric" }).format());

function App() {
  const [prompt, setPrompt] = useState<ImageAction | null>(null);
  return (
    <>
      <Recap onStarPrompt={setPrompt} />
      {prompt && (
        <StarPrompt
          action={prompt}
          dismiss={() => setPrompt(null)}
          openRepository={() => send("openRepository")}
        />
      )}
    </>
  );
}

function Recap({ onStarPrompt }: { onStarPrompt: (action: ImageAction) => void }) {
  const [choice, setChoice] = useState(initial);
  const [switching, setSwitching] = useState(false);
  const [data, setData] = useState<Snapshot>({
    Years: {},
    Issues: {},
    Files: 0,
    Imported: 0,
    Rows: 0,
    Notice: "",
  });
  const [progress, setProgress] = useState<Progress | null>({ done: 0, total: 0 });
  const [year, setYear] = useState(currentYear);
  const [naming, setNaming] = useState<NameRequest | null>(null);
  const [details, setDetails] = useState(false);
  const [notice, setNotice] = useState("");
  const [story, setStory] = useState<WrappedReport | null>(null);
  const [batch, setBatch] = useState<Progress | "saved" | "failed" | null>(null);
  useEffect(() => {
    if (typeof batch !== "string") return;
    const timer = window.setTimeout(() => setBatch(null), 3000);
    return () => window.clearTimeout(timer);
  }, [batch]);
  const [page, setPage] = useState("home");
  useEffect(() => {
    window.update = (x) => {
      if ("imageExport" in x) {
        setBatch(x.imageExport === "cancelled" ? null : x.imageExport);
        return;
      }
      if ("starPrompt" in x) {
        onStarPrompt(x.starPrompt);
        return;
      }
      if ("done" in x) {
        setProgress(x);
        setNotice("");
        return;
      }
      setProgress(null);
      if ("devices" in x) {
        setNaming(x);
        return;
      }
      setNaming(null);
      if ("error" in x) {
        setNotice(x.error);
        return;
      }
      setData(x);
      setNotice(x.Notice);
      setYear((old) => (x.Years[old] ? old : Number(Object.keys(x.Years).at(-1)) || currentYear));
    };
    send("scan");
  }, [onStarPrompt]);
  const years = Object.keys(data.Years)
    .map(Number)
    .sort((a, b) => b - a);
  const y = data.Years[year];
  const rows = y ? ranking(y.Models) : [];
  const devices = y ? Object.keys(y.Machines).length : 0;
  const total = rows.reduce((n, r) => n + r.tokens, 0);
  const issues = Object.entries(data.Issues).map(
    ([k, n]) => translateMessage(k) + " · " + count(n),
  );
  if (y?.Models[""])
    issues.push(
      tr("未识别的模型统一计入其他模型。", "Unrecognized models are grouped under Other models."),
    );
  if (y?.Missing)
    issues.push(
      tr(
        count(y.Missing) + " 条用量缺少本地费率，只计 Token。",
        "Tokens only for " + units(y.Missing, "条记录", "record") + " without local pricing.",
      ),
    );
  if (y && !y.Prompts?.length)
    issues.push(
      tr("只有用量记录，本年将展示模型用量。", "Only model usage is available this year."),
    );
  if (y && !total)
    issues.push(
      tr(
        "没有可核对的 Token 记录，将展示提示词回顾。",
        "No token counts available. Showing prompt history.",
      ),
    );
  const exporting = batch !== null && typeof batch !== "string";
  const close = () => {
    if (exporting) return;
    setBatch(null);
    setPage("home");
    setStory(null);
  };
  const open = () => {
    if (!y) return;
    setNotice("");
    try {
      const report = y.Prompts?.length ? reportOf(y, year) : null;
      setStory(report);
      setPage(total ? "models" : devices > 1 ? "machines" : "story");
    } catch {
      if (total) setPage("models");
      else setNotice("部分会话无法整理，请重新扫描或导入 CSV。");
    }
  };
  const saveAll = async (card?: () => Promise<Blob>) => {
    if (!y || exporting) return;
    setBatch({ done: 0, total: 0 });
    try {
      const png = await exportImages({
        models: total ? () => chartPng(rows, year, total) : undefined,
        machines: devices > 1 && <Computers machines={y.Machines} anonymous />,
        report: story,
        card,
        progress: (done, total) => setBatch({ done, total }),
      });
      send("saveAll", { year, png });
    } catch {
      setBatch("failed");
    }
  };
  const batchLabel = () => {
    if (batch === "saved") return tr("已导出", "Exported");
    if (batch === "failed") return tr("重试导出", "Retry export");
    if (!batch) return tr("导出全部图片", "Export all");
    if (batch.done < batch.total) return `${batch.done + 1} / ${batch.total}`;
    return tr("导出中…", "Exporting…");
  };
  const batchButton = (card?: () => Promise<Blob>) => (
    <button
      className="story-control batch-export"
      data-size="lg"
      disabled={exporting}
      title={
        batch === "failed"
          ? tr("点击重试导出", "Click to retry the export")
          : tr(
              "按顺序将本年回顾保存为一份 ZIP，包含各页 PNG 图片",
              "Save this year's pages in order as PNGs in one ZIP",
            )
      }
      onClick={() => void saveAll(card)}
    >
      <FileArchive />
      <span aria-live="polite">{batchLabel()}</span>
    </button>
  );
  const storyNext = story ? () => setPage("story") : undefined;
  const models = (next: (() => void) | undefined) => (
    <IntroSlide
      key="models"
      id="models"
      close={close}
      next={next}
      save={async () => transfer(await chartPng(rows, year, total), "save", year)}
    >
      <ModelChart rows={rows} total={total} />
    </IntroSlide>
  );
  let slide: ReactNode;
  if (page === "models") {
    slide = models(devices > 1 ? () => setPage("machines") : storyNext);
  } else if (page === "machines" && y) {
    slide = (
      <IntroSlide
        key="machines"
        id="machines"
        batchButton={total > 0 && batchButton()}
        close={close}
        next={storyNext}
        {...(total ? { previous: () => setPage("models") } : {})}
      >
        <Computers machines={y.Machines} />
      </IntroSlide>
    );
  } else if (page === "story" && story) {
    slide = (
      <Boundary
        backup={total ? models(undefined) : <button onClick={close}>{tr("返回", "Back")}</button>}
      >
        <WrappedStory
          leader={leader(rows)}
          report={story}
          appearance="dark"
          onClose={close}
          shareImage={window.go ? undefined : (blob) => transfer(blob, "share", year)}
          saveImage={(blob) => transfer(blob, "save", year)}
          batchButton={batchButton}
        />
      </Boundary>
    );
  }
  if (slide) {
    return (
      <>
        {slide}
        {batch === "failed" && (
          <div className="export-error" role="alert">
            <Info size={18} />
            {tr("图片导出失败，请在末页重试。", "Export failed. Try again on the last page.")}
          </div>
        )}
      </>
    );
  }
  return (
    <main className="cover">
      <h1>{title()}</h1>
      {notice && !progress && (
        <div key={notice} role="status" className="notice" onAnimationEnd={() => setNotice("")}>
          {translateMessage(notice)}
        </div>
      )}
      <div className="preferences">
        <label className="language">
          <Languages size={17} aria-hidden="true" />
          <span>{tr("中文", "EN")}</span>
          <ChevronDown size={14} />
          <select
            aria-label={tr("语言", "Language")}
            value={choice}
            disabled={switching}
            onChange={async (e) => {
              const value = preference(e.target.value);
              setSwitching(true);
              try {
                await changeLanguage(value);
                setChoice(value);
              } finally {
                setSwitching(false);
              }
            }}
          >
            <option value="system">{tr("跟随系统", "System default")}</option>
            <option value="zh">简体中文</option>
            <option value="en">English</option>
          </select>
        </label>
        <div className="year">
          {years.length > 1 ? (
            <>
              <select
                aria-label={tr("年份", "Year")}
                value={year}
                onChange={(e) => setYear(Number(e.target.value))}
              >
                {years.map((k) => (
                  <option key={k}>{k}</option>
                ))}
              </select>
              <ChevronDown />
            </>
          ) : (
            year
          )}
        </div>
      </div>
      <div className="mark">{mark}</div>
      <div className="water" aria-hidden="true">
        <div>{mark}</div>
      </div>
      <div className="summary" aria-live="polite">
        {progress ? (
          <>
            <h2>{tr("正在读取这一年…", "Reading your year…")}</h2>
            <div className="track">
              <i
                style={{
                  width: (progress.total ? (100 * progress.done) / progress.total : 0) + "%",
                }}
              />
            </div>
            <p>
              {progress.total
                ? count(progress.done) + " / " + units(progress.total, "个文件", "file")
                : tr("正在查找本地会话", "Looking for local sessions")}
            </p>
          </>
        ) : y ? (
          <>
            <h2>
              {total
                ? compact(total) + tr(" 个 Token", " tokens")
                : units(y.Prompts?.length ?? 0, "条提示词", "prompt")}
            </h2>
            <p>
              {[
                devices > 1 ? units(devices, "台电脑", "computer") : "",
                rows.some((r) => r.id)
                  ? units(rows.filter((r) => r.id).length, "个模型", "model")
                  : "",
                units(Object.keys(y.Days).length, "个活跃日", "active day"),
                total > 0 && y.Prompts?.length ? units(y.Prompts.length, "条提示词", "prompt") : "",
              ]
                .filter(Boolean)
                .join(tr("　", " · "))}
            </p>
          </>
        ) : (
          <>
            <h2>{tr("还没找到会话。", "No sessions found yet.")}</h2>
            <p>
              {tr(
                "可以添加日志目录或导入其他设备的 CSV。",
                "Add a log folder or import a CSV from another computer.",
              )}
            </p>
          </>
        )}
        {!progress && (
          <button className="detail" onClick={() => setDetails(true)}>
            {issues.length ? <Info /> : <Check />}
            {issues.length
              ? tr("数据明细 · ", "Details · ") + units(issues.length, "项提醒", "note")
              : tr("查看数据明细", "View details")}
            <ChevronRight />
          </button>
        )}
      </div>
      <div className="bottom">
        <div className="actions">
          <button disabled={!!progress} onClick={() => send("import")}>
            <ArrowDownToLine />
            {tr("导入其他电脑的 CSV", "Import CSV")}
          </button>
          <button
            disabled={!!progress || !data.Rows}
            onClick={() => send("export")}
            aria-label={tr("导出全部年份 CSV", "Export all years as CSV")}
          >
            <ArrowUpFromLine />
            {tr("导出 CSV", "Export CSV")}
          </button>
          <button disabled={!!progress} onClick={() => send("folder")}>
            <FolderPlus />
            {tr("添加目录", "Add folder")}
          </button>
          {progress ? (
            <button className="solid" onClick={() => send("cancel")}>
              {tr("停止扫描", "Stop scan")}
            </button>
          ) : (
            <>
              <button
                className="refresh"
                aria-label={tr("重新扫描", "Rescan")}
                onClick={() => send("scan")}
              >
                <RotateCw />
              </button>
              <button className="solid" disabled={!y} onClick={open}>
                {tr("开始", "Start")}
                <ArrowRight />
              </button>
            </>
          )}
        </div>
      </div>
      {naming && (
        <NameDevices
          request={naming}
          cancel={() => send("discardImport")}
          skip={() => send("skipNames")}
          save={(names) => send("nameImport", { names })}
        />
      )}
      {details && (
        <Details data={data} rows={rows} y={y} issues={issues} close={() => setDetails(false)} />
      )}
    </main>
  );
}

async function start() {
  if (!Map.groupBy) {
    Map.groupBy = function <K, T>(items: Iterable<T>, key: (value: T, i: number) => K) {
      const out = new Map<K, T[]>();
      let i = 0;
      for (const item of items) {
        const k = key(item, i++);
        const list = out.get(k) ?? [];
        list.push(item);
        out.set(k, list);
      }
      return out;
    };
  }
  await initializeGT({
    defaultLocale: "en-US",
    locales: ["en", "zh"],
    loadTranslations: async (requested) => (requested === "zh" ? zh : {}),
  });
  await initLanguage();
  createRoot(document.getElementById("root")!).render(
    <GTProvider>
      <App />
    </GTProvider>,
  );
}
void start();
