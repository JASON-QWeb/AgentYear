import { GTProvider } from "gt-react";
import type { ReactNode } from "react";
import { flushSync } from "react-dom";
import { createRoot } from "react-dom/client";

import exportStyles from "../build/exportStyles.json";
import type { WrappedReport } from "./stats/wrappedReport";
import { canvasPng, ensureWrappedFonts } from "./story/scene";
import { LOOKS, slidesOf, StaticSlideContext } from "./story/slides";
import { metrics } from "./story/stage";
import { WRAPPED_CSS } from "./story/styles";
import { slideVars, StorySlide } from "./story/WrappedStory";

export function imageBase64(blob: Blob) {
  return new Promise<string>((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result).split(",")[1]!);
    reader.onerror = () => reject(reader.error);
    reader.readAsDataURL(blob);
  });
}

const vp = metrics(1200, 750);

// Keep viewport-relative sizing in the machine chart relative to the unscaled page.
const css = exportStyles.replace(
  /([\d.]+)v([wh])(?=[,; )])/g,
  (_, n, dim) => `${(Number(n) * (dim === "w" ? vp.w : vp.h)) / 100}px`,
);

// Serialize only the slide. The app controls, hover details and transitions stay outside it.
async function snapshot(slide: HTMLElement) {
  const copy = slide.cloneNode(true) as HTMLElement;
  copy.style.zoom = "2";
  copy.querySelectorAll("[data-thread]").forEach((node) => node.removeAttribute("data-thread"));
  const style = document.createElement("style");
  style.textContent = `${css}
    ${WRAPPED_CSS}
    * { animation: none !important; will-change: auto !important; }
    .hz-up, .hz-growy, .hz-beat { transform: none; }
    .hz-fade, .hz-lit { opacity: 1; }
    .wr-out { fill: rgba(247,242,255,.15); }
    .modelSlide { position: absolute; }`;
  copy.prepend(style);
  const { w, h } = vp;
  const canvas = document.createElement("canvas");
  canvas.width = w * 2;
  canvas.height = h * 2;
  const html = new XMLSerializer().serializeToString(copy);
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="${canvas.width}" height="${canvas.height}">
    <foreignObject width="100%" height="100%">${html}</foreignObject>
  </svg>`;
  const image = new Image();
  image.src = "data:image/svg+xml;charset=utf-8," + encodeURIComponent(svg);
  await image.decode();
  const ctx = canvas.getContext("2d")!;
  ctx.drawImage(image, 0, 0);
  // A cloned canvas has no pixels. Draw the original layers directly at print resolution.
  const origin = slide.getBoundingClientRect();
  ctx.scale(2, 2);
  for (const layer of slide.querySelectorAll("canvas")) {
    const rect = layer.getBoundingClientRect();
    ctx.drawImage(layer, rect.left - origin.left, rect.top - origin.top, rect.width, rect.height);
  }
  return canvasPng(canvas);
}

type RenderPng = () => Promise<Blob>;

export async function exportImages({
  models,
  machines,
  report,
  card,
  progress,
}: {
  models?: RenderPng;
  machines?: ReactNode;
  report: WrappedReport | null;
  card?: RenderPng;
  progress: (done: number, total: number) => void;
}) {
  await ensureWrappedFonts();
  const host = document.createElement("div");
  host.setAttribute("aria-hidden", "true");
  host.style.cssText = "position:fixed;right:100%;top:0;pointer-events:none;contain:strict";
  document.body.append(host);
  const root = createRoot(host);
  const render = (content: ReactNode) => {
    flushSync(() =>
      root.render(
        <GTProvider>
          <StaticSlideContext.Provider value={true}>
            <div
              lang={document.documentElement.lang}
              style={{ position: "relative", width: vp.w, height: vp.h, lineHeight: 1.5 }}
            >
              {content}
            </div>
          </StaticSlideContext.Provider>
        </GTProvider>,
      ),
    );
    return snapshot(host.firstElementChild as HTMLElement);
  };
  const slides = report && card ? slidesOf(report) : [];
  const total = Number(!!models) + Number(!!machines) + slides.length;
  const images: { id: string; png: string }[] = [];
  const append = async (id: string, png: Promise<Blob>) => {
    images.push({ id, png: await imageBase64(await png) });
    progress(images.length, total);
  };
  try {
    progress(0, total);
    if (models) await append("models", models());
    if (machines) {
      await append(
        "machines",
        render(
          <section className="modelSlide" data-slide="machines">
            {machines}
          </section>,
        ),
      );
    }
    if (report && card) {
      for (const id of slides) {
        if (id === "finale") {
          await append(id, card());
          continue;
        }
        await append(
          id,
          render(
            <div className="hz-root hg-root" style={{ position: "absolute" }}>
              <div
                className="hz-canvas"
                style={{ ...slideVars(LOOKS[id], vp), width: vp.w, height: vp.h }}
              >
                <div className="hz-beat">
                  <StorySlide id={id} report={report} vp={vp} />
                </div>
              </div>
            </div>,
          ),
        );
      }
    }
    return JSON.stringify(images);
  } finally {
    root.unmount();
    host.remove();
  }
}
