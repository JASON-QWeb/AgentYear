import type { WrappedReport } from "../stats/wrappedReport";
import { plural, T, useGT, useLocale } from "gt-react";
import { ChevronLeftIcon, ChevronRightIcon, PauseIcon, PlayIcon, RotateCwIcon } from "lucide-react";
import { type ReactNode, useEffect, useRef, useState } from "react";

import { useStableCallback } from "./useStableCallback";
import { observeResize } from "./observeResize";

import { Button } from "./button";
import type { Leader } from "../models";
import { type CardFrame, ensureWrappedFonts } from "./scene";
import { buildShareCard, exportShareCard, type ShareCardCopy } from "./shareCard";
import {
  AgentsSlide,
  AwaySlide,
  ENDING,
  FamiliesSlide,
  HandoffsSlide,
  HoursSlide,
  LaunchesSlide,
  LongestThreadSlide,
  LOOKS,
  MainModelSlide,
  PromptsPerDaySlide,
  type SlideId,
  type SlideLook,
  slidesOf,
  SpendSlide,
  StartSlide,
  TitleSlide,
  WorkdaySlide,
} from "./slides";

import {
  CardStage,
  clamp,
  cssVars,
  finaleLayout,
  metrics,
  prefersReducedMotion,
  type ShareCardImage,
  type Vp,
} from "./stage";
import { WRAPPED_CSS } from "./styles";

export const slideVars = (look: SlideLook, vp: Vp) =>
  cssVars({
    "--hz-m": `${look.id === "finale" && vp.portrait ? finaleLayout(vp).edge : vp.m}px`,
    "--hg-bg": look.bg,
    "--hg-ink": look.ink,
    "--hg-dim": look.dim,
    "--hg-accent": look.accent,
    "--hg-chrome": look.dark ? "#F5F6F8" : "#111318",
    // The theme tokens the shared Button reads, so its controls take each slide's colours.
    "--background": "var(--hg-bg)",
    "--secondary":
      look.id === "finale" ? "#ffffff70" : "color-mix(in srgb,var(--hg-bg) 84%,var(--hg-chrome))",
    "--contrast-secondary-foreground": look.id === "finale" ? "var(--hg-ink)" : "var(--hg-chrome)",
    "--contrast-ring": "var(--hg-chrome)",
    "--control-radius": look.id === "finale" ? "999px" : "10px",
  });

function useShareCopy(report: WrappedReport, leader: Leader): ShareCardCopy {
  const gt = useGT();
  const locale = useLocale();
  const agents = Math.max(1, report.peakAgents);
  return {
    locale,
    prompts: gt`${plural({ count: report.prompts }, { one: "prompt", other: "prompts" })}`,
    longestThread: gt`${plural(
      { count: report.longestThread?.prompts ?? 0 },
      { one: "prompt in one thread", other: "prompts in one thread" },
    )}`,
    threads: gt`${plural({ count: report.settledThreads }, { one: "thread done", other: "threads done" })}`,
    agents: gt`${plural({ count: agents }, { one: "agent at once", other: "agents at once" })}`,
    activeDays: gt`${plural(
      { count: report.daily.length },
      { one: "active day", other: "active days" },
    )}`,
    workdayHours: gt`${plural(
      { count: Math.round(report.workday?.agentHours ?? 0) },
      { one: "agent hour in one day", other: "agent hours in one day" },
    )}`,
    busiestHour: gt`my busiest hour`,
    leader,
  };
}

const storySlides = {
  start: StartSlide,
  families: FamiliesSlide,
  mainModel: MainModelSlide,
  spend: SpendSlide,
  launches: LaunchesSlide,
  handoffs: HandoffsSlide,
  hours: HoursSlide,
  promptsPerDay: PromptsPerDaySlide,
  agents: AgentsSlide,
  away: AwaySlide,
  longestThread: LongestThreadSlide,
  workday: WorkdaySlide,
  title: TitleSlide,
};

export function StorySlide({
  id,
  report,
  vp,
  threadTitles,
}: {
  readonly id: Exclude<SlideId, "finale">;
  readonly report: WrappedReport;
  readonly vp: Vp;
  readonly threadTitles?: Readonly<Record<string, string>> | undefined;
}) {
  const Slide = storySlides[id];
  return (
    <Slide
      report={report}
      vp={vp}
      look={LOOKS[id]}
      threadTitle={(threadId) => threadTitles?.[threadId]}
    />
  );
}

export function WrappedStory({
  report,
  leader,
  appearance,
  threadTitles,
  shareImage,
  saveImage,
  batchButton,
  onToneChange,
  onClose,
}: {
  readonly report: WrappedReport;
  readonly leader: Leader;
  readonly appearance: CardFrame;
  /** Titles by thread id, for the slides that show one while a pointer is on it. */
  readonly threadTitles?: Readonly<Record<string, string>> | undefined;
  readonly shareImage?: ShareCardImage | undefined;
  readonly saveImage?: ShareCardImage | undefined;
  readonly batchButton?: (card: () => Promise<Blob>) => ReactNode;
  /** Tells an app around the page whether its status bar needs light text. */
  readonly onToneChange?: ((dark: boolean) => void) | undefined;
  readonly onClose: () => void;
}) {
  const gt = useGT();
  const locale = useLocale();
  const canvasRef = useRef<HTMLDivElement>(null);
  const [vp, setVp] = useState(() => metrics(window.innerWidth, window.innerHeight));
  const [at, setAt] = useState(() => ({ index: 0, run: 1 }));
  const shareCopy = useShareCopy(report, leader);
  const slides = slidesOf(report);
  const last = slides.length - 1;
  const [curtain, setCurtain] = useState<{
    look: SlideLook;
    dir: "next" | "prev";
    run: number;
  } | null>(null);
  const [paused, setPaused] = useState(prefersReducedMotion);
  const [frame, setFrame] = useState<CardFrame>(appearance);
  const [, setFontsReady] = useState(false);
  const swipe = useRef<{ x: number; y: number } | null>(null);

  const id = slides[at.index]!;
  const look = id === "finale" ? ENDING : LOOKS[id];

  const goTo = useStableCallback((next: number) => {
    const index = clamp(0, next, last);
    if (index === at.index) return;
    if (!prefersReducedMotion()) {
      setCurtain({ look, dir: index > at.index ? "next" : "prev", run: at.run });
    }
    setAt({ index, run: at.run + 1 });
  });
  const toggle = useStableCallback(() => {
    if (at.index === last) {
      setPaused(false);
      goTo(0);
    } else setPaused((value) => !value);
  });
  const step = useStableCallback((delta: number) => goTo(at.index + delta));
  const close = useStableCallback(onClose);

  useEffect(() => {
    const element = canvasRef.current;
    if (!element) return;
    const read = () => setVp(metrics(element.clientWidth, element.clientHeight));
    read();
    return observeResize(element, read);
  }, []);

  useEffect(() => {
    let alive = true;
    void ensureWrappedFonts().then(() => alive && setFontsReady(true));
    return () => {
      alive = false;
    };
  }, []);

  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.metaKey || event.ctrlKey || event.altKey) return;
      // The command palette and other dialogs open over the story and keep their own keys.
      if ((event.target as Element).closest?.('[role="dialog"]')) return;
      if (event.key === "Escape") close();
      else if (event.key === "ArrowRight") step(1);
      else if (event.key === "ArrowLeft") step(-1);
      else if (event.key === " ") {
        // A control reached with Tab keeps its own Space.
        if (document.activeElement?.closest("button, a[href], input, select, textarea")) return;
        toggle();
      } else return;
      event.preventDefault();
      event.stopPropagation();
    };
    window.addEventListener("keydown", onKey, { capture: true });
    return () => window.removeEventListener("keydown", onKey, { capture: true });
  }, [close, step, toggle]);

  const tellTone = useStableCallback((dark: boolean) => onToneChange?.(dark));
  useEffect(() => tellTone(look.dark), [look.dark, tellTone]);

  const layout = vp.portrait ? "port" : "land";
  const exportPng = () => exportShareCard(report, layout, frame, shareCopy);
  const finale = id === "finale" ? finaleLayout(vp) : null;

  return (
    <div
      className="hz-root hg-root"
      lang={locale}
      onClick={(event) => {
        // A pointer click must not leave a control focused, or the next Space presses it again.
        if (event.detail > 0 && document.activeElement instanceof HTMLButtonElement) {
          document.activeElement.blur();
        }
      }}
    >
      <style>{WRAPPED_CSS}</style>
      <div
        ref={canvasRef}
        className="hz-canvas"
        data-slide={id}
        data-tone={look.dark ? "dark" : "light"}
        style={slideVars(look, vp)}
        onPointerDown={(event) => {
          swipe.current = (event.target as Element).closest("button")
            ? null
            : { x: event.clientX, y: event.clientY };
        }}
        onPointerUp={(event) => {
          const start = swipe.current;
          swipe.current = null;
          if (!start) return;
          const dx = event.clientX - start.x;
          if (Math.abs(dx) > 44 && Math.abs(dx) > Math.abs(event.clientY - start.y) * 1.3) {
            step(dx < 0 ? 1 : -1);
          }
        }}
        onPointerCancel={() => {
          swipe.current = null;
        }}
      >
        <div key={at.run} className="hz-beat">
          {id === "finale" ? (
            <CardStage
              year={report.year}
              vp={vp}
              scene={buildShareCard(report, layout, frame, shareCopy)}
              caption={gt`See you next year.`}
              frame={frame}
              setFrame={setFrame}
              exportPng={exportPng}
              batchButton={batchButton?.(exportPng)}
              shareImage={shareImage}
              saveImage={saveImage}
              onBack={() => step(-1)}
              onReplay={toggle}
              onClose={close}
            />
          ) : (
            <StorySlide id={id} report={report} vp={vp} threadTitles={threadTitles} />
          )}
        </div>

        <div className="hg-chrome">
          {finale && !finale.bar ? null : (
            <div className="hz-transport" style={{ bottom: finale?.ctlBottom }}>
              <Button
                size={finale ? "lg" : "touch"}
                onClick={() => (at.index === 0 ? close() : step(-1))}
              >
                <ChevronLeftIcon />
                <T>Back</T>
              </Button>
              {at.index === last ? null : (
                <Button size="touch" aria-pressed={paused} onClick={toggle}>
                  <span className="progress-clip">
                    <span
                      key={at.run}
                      className={`hz-pill-prog run${paused ? " hold" : ""}`}
                      style={{ background: look.accent, ...cssVars({ "--dur": `${look.dur}ms` }) }}
                      onAnimationEnd={() => step(1)}
                    />
                  </span>
                  {paused ? <PlayIcon /> : <PauseIcon />}
                  {paused ? gt`Play` : gt`Pause`}
                </Button>
              )}
              {at.index === last ? (
                <Button size="lg" onClick={toggle}>
                  <RotateCwIcon />
                  <T>Replay</T>
                </Button>
              ) : (
                <Button size="touch" onClick={() => step(1)}>
                  <T>Next</T>
                  <ChevronRightIcon />
                </Button>
              )}
            </div>
          )}
        </div>

        {curtain ? (
          <div
            key={curtain.run}
            className={`hg-curtain ${curtain.dir}`}
            style={slideVars(curtain.look, vp)}
            onAnimationEnd={(event) => {
              if (event.target === event.currentTarget) setCurtain(null);
            }}
          >
            <div className="hg-curtain-inner" />
          </div>
        ) : null}
      </div>
    </div>
  );
}
