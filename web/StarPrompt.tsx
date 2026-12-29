import { useLayoutEffect, useRef } from "react";
import { ArrowUpRight, Check, X } from "lucide-react";
import paths from "../build/icons.json";
import { tr } from "./locale";

export type ImageAction = "save" | "share";

function StarArt() {
  return (
    <svg className="star-art" viewBox="0 0 252 136" aria-hidden="true" fill="currentColor">
      <g fillRule="evenodd" transform="translate(59 33) scale(.52)">
        {paths.companions.map((d) => (
          <path key={d} d={d} />
        ))}
      </g>
      <g className="star-glint">
        <path
          transform="rotate(9 119 40)"
          fill="#ffda4a"
          stroke="currentColor"
          strokeWidth="2.6"
          strokeLinejoin="round"
          d="M115 16Q119 8 123 16L130 29L145 31Q153 32 147 39L136 49L139 64Q140 71 133 68L119 61L105 68Q98 71 99 64L102 49L91 39Q85 32 93 31L108 29Z"
        />
        <path
          d="M103 37L111 36L115 29"
          stroke="#fff9ca"
          strokeWidth="3.2"
          strokeLinecap="round"
          fill="none"
        />
      </g>
      <path d="M56 50Q57 61 66 62Q57 63 56 74Q55 63 46 62Q55 61 56 50M204 32Q205 46 217 47Q205 48 204 62Q203 48 191 47Q203 46 204 32" />
      <path
        d="M72 26l5 8m-18 1 8 6m103-13-6 9m17 1-8 5M29 97h8m-4-4v8m180-18h10m-5-5v10"
        stroke="currentColor"
        strokeWidth="3.2"
        strokeLinecap="round"
        fill="none"
      />
    </svg>
  );
}

export function StarPrompt({
  action,
  dismiss,
  openRepository,
}: {
  action: ImageAction;
  dismiss: () => void;
  openRepository: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  useLayoutEffect(() => {
    const el = dialog.current!;
    el.showModal();
    // Close before React removes the element so the browser can restore focus.
    return () => el.close();
  }, []);

  return (
    <dialog
      ref={dialog}
      className="star-prompt"
      role="dialog"
      aria-labelledby="star-title"
      aria-describedby="star-status star-copy"
      onKeyDown={(event) => event.stopPropagation()}
      onCancel={dismiss}
    >
      <div className="star-hero">
        <span id="star-status">
          <Check size={15} strokeWidth={2.6} />
          {action === "save" ? tr("图片已保存", "Image saved") : tr("分享成功", "Image shared")}
        </span>
        <button className="star-close" aria-label={tr("关闭", "Close")} onClick={dismiss}>
          <X size={18} />
        </button>
        <StarArt />
      </div>
      <h2 id="star-title">{tr("喜欢这份年度回顾吗？", "Enjoyed your year in review?")}</h2>
      <p id="star-copy">
        {tr("在 GitHub 上给 AgentYear 点颗星，", "A GitHub star for AgentYear would")}
        <br />
        {tr("这会对我有很大帮助，谢谢", "mean a lot to me. Thank you!")}
      </p>
      <div className="star-actions">
        <button onClick={dismiss}>{tr("不用了", "No thanks")}</button>
        <button
          className="star-visit"
          onClick={() => {
            dismiss();
            openRepository();
          }}
        >
          <svg
            width="18"
            height="18"
            viewBox="0 0 24 24"
            fill="currentColor"
            fillRule="evenodd"
            aria-hidden="true"
          >
            {paths.github.map((d) => (
              <path key={d} d={d} />
            ))}
          </svg>
          {tr("前往 GitHub", "Open GitHub")}
          <ArrowUpRight size={16} />
        </button>
      </div>
    </dialog>
  );
}
