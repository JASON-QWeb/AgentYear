import test from "node:test";
import assert from "node:assert/strict";
import {
  preference,
  resolveLanguage,
  translateMessage,
  useLanguageForText,
} from "../web/locale.ts";
import { title, leader, ranking, compact } from "../web/models.ts";

test("follow the system on first launch or after reset", () => {
  for (const tag of ["zh", "zh-CN", "zh-Hant-TW", "zh_HK"])
    assert.equal(resolveLanguage(preference(null), tag), "zh");
  for (const tag of ["en-US", "ja", "de-DE", ""])
    assert.equal(resolveLanguage(preference("invalid"), tag), "en");
  assert.equal(resolveLanguage("zh", "en-US"), "zh");
  assert.equal(resolveLanguage("en", "zh-CN"), "en");
});
test("switch card copy, messages and units without changing usage", () => {
  const model = { "gpt-5.5": { Input: 810000, Output: 400000, Prompts: 2 } };
  useLanguageForText("en");
  assert.equal(title(), "Your Year with Agents");
  assert.equal(leader(ranking(model)).usage, "1.21M tokens");
  assert.equal(
    translateMessage("已导出全部年份，共 1234 条记录。"),
    "Exported all years · 1,234 records",
  );
  useLanguageForText("zh");
  assert.equal(compact(1210000), "121 万");
  assert.equal(title(), "你和Agent的年度回顾");
});
