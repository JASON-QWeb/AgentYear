import { useEffect, useRef, useState } from "react";
import { Laptop, X } from "lucide-react";
import { tr, units, translateMessage } from "./locale";

export type DeviceNames = Record<string, string>;
export type NameRequest = {
  devices: { ID: string; File: string; Rows: number }[];
  problem?: string;
};
const valid = (name: string) => /^[\p{L}\p{N}][\p{L}\p{N} ._·()（）-]{0,31}$/u.test(name.trim());

export function NameDevices({
  request,
  save,
  cancel,
  skip,
}: {
  request: NameRequest;
  save: (names: DeviceNames) => void;
  cancel: () => void;
  skip: () => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const [values, setValues] = useState<DeviceNames>({});
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    const el = dialog.current!;
    el.showModal();
    el.querySelector("input")?.focus();
    return () => el.close();
  }, []);
  useEffect(() => setBusy(false), [request]);
  const ready = request.devices.every(({ ID }) => valid(values[ID] ?? ""));
  const dismiss = () => {
    if (!busy) {
      setBusy(true);
      cancel();
    }
  };
  return (
    <dialog
      className="device-prompt"
      ref={dialog}
      aria-labelledby="device-title"
      onCancel={(e) => {
        e.preventDefault();
        dismiss();
      }}
    >
      <form
        className="sheet"
        onSubmit={(e) => {
          e.preventDefault();
          if (busy || !ready) return;
          setBusy(true);
          save(Object.fromEntries(request.devices.map(({ ID }) => [ID, values[ID]!.trim()])));
        }}
      >
        <header>
          <h2 id="device-title">{tr("给电脑起个名字", "Name your computer")}</h2>
          <button
            type="button"
            aria-label={tr("取消导入", "Cancel import")}
            onClick={dismiss}
            disabled={busy}
          >
            <X />
          </button>
        </header>
        <div className="scroll">
          <p>
            {tr(
              "这些记录缺少电脑名称。填写昵称可在回顾中区分设备。暂不命名也会计入总用量。",
              "Use a nickname to identify these records in your recap. If you skip this step, usage still counts.",
            )}
          </p>
          {request.devices.map(({ ID, File, Rows }, index) => {
            const name = values[ID] ?? "";
            const invalid = !!name && !valid(name);
            return (
              <label key={ID} className="device-field">
                <span>
                  <Laptop size={17} />
                  <b>
                    {request.devices.length > 1
                      ? tr("电脑 ", "Computer ") + (index + 1) + " · "
                      : ""}
                    {File}
                  </b>
                  {units(Rows, "条记录", "record")}
                </span>
                <input
                  autoFocus={index === 0}
                  autoComplete="off"
                  aria-label={tr("电脑名称 ", "Computer name ") + (index + 1)}
                  value={name}
                  aria-invalid={invalid}
                  maxLength={32}
                  placeholder={tr("例如：书房电脑", "For example, Home PC")}
                  disabled={busy}
                  onChange={(e) => setValues((prev) => ({ ...prev, [ID]: e.target.value }))}
                />
                {invalid && (
                  <small>
                    {tr(
                      "请用文字或数字开头，可加空格、点、括号、短横线或下划线。",
                      "Start with a letter or number. Spaces, dots, parentheses, hyphens and underscores are allowed.",
                    )}
                  </small>
                )}
              </label>
            );
          })}
          <p>
            {tr(
              "名称会保存在本机，也会写入新导出的 CSV。原文件保持不变。",
              "Names are saved locally and included in new CSV exports. The original file stays unchanged.",
            )}
          </p>
          {request.problem && <p role="alert">{translateMessage(request.problem)}</p>}
        </div>
        <footer>
          <button type="button" onClick={dismiss} disabled={busy}>
            {tr("取消导入", "Cancel import")}
          </button>
          <button
            type="button"
            disabled={busy}
            onClick={() => {
              setBusy(true);
              skip();
            }}
          >
            {tr("暂不命名", "Skip for now")}
          </button>
          <button type="submit" className="solid" disabled={busy || !ready}>
            {tr("保存并导入", "Save and import")}
          </button>
        </footer>
      </form>
    </dialog>
  );
}
