import { setLocale } from "gt-react";
import { preference, resolveLanguage, useLanguageForText, type Preference } from "./locale";
import { title } from "./models";

declare global {
  interface Window {
    agentPreferences?: { choice: string; system: string };
  }
}
let system = navigator.language;
export let initial: Preference = "system";
export async function initLanguage() {
  if (window.agentPreferences) {
    system = window.agentPreferences.system;
    initial = preference(window.agentPreferences.choice);
  } else {
    try {
      initial = preference(localStorage.getItem("agentyear-language"));
    } catch {
      /* Nonpersistent web view. */
    }
    if (window.go?.main.Desktop.SystemLanguage)
      system = await window.go.main.Desktop.SystemLanguage();
  }
  await changeLanguage(initial);
}
export async function changeLanguage(choice: Preference) {
  const locale = resolveLanguage(choice, system);
  await setLocale(locale === "en" ? "en-US" : "zh");
  useLanguageForText(locale);
  document.documentElement.lang = locale === "zh" ? "zh-CN" : "en";
  document.title = title();
  if (window.agentPreferences) {
    window.webkit.messageHandlers.annual.postMessage({ action: "language", choice });
  } else {
    try {
      localStorage.setItem("agentyear-language", choice);
    } catch {
      /* Session only. */
    }
    if (window.go?.main.Desktop.SetLanguage) await window.go.main.Desktop.SetLanguage(locale);
  }
}
