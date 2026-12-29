import test from "node:test";
import assert from "node:assert/strict";
import { familyOf, label, leader, ranking, modelIcon } from "../web/models.ts";

function usage(Input, Output, Prompts) {
  return { Input, Output, Prompts };
}

test("Grok Build uses the Grok icon and keeps model families distinct", () => {
  assert.equal(modelIcon("grok-4.6"), "grok");
  assert.equal(modelIcon("composer-2"), "grok");
  assert.equal(label("cursor-auto"), "Grok Build Auto");
  assert.notEqual(familyOf("composer-2"), familyOf("grok-4.6"));
});

test("the named model with the most input + output tokens owns the card", () => {
  const totals = {
    "gpt-5.5": usage(50, 2, 120),
    "deepseek-v4-flash": usage(13, 40, 1),
    "": usage(60, 40, 3),
  };
  const best = leader(ranking(totals));
  assert.equal(best.icon, "deepseek");
  assert.equal(best.name, "DeepSeek V4 Flash");
  assert.equal(best.usage, "53 个 Token");
  assert.equal(
    leader(ranking({ "gemini-4-neon": usage(0, 0, 22), "claude-opus-5.5": usage(0, 0, 25) })).icon,
    "claude",
  );
  assert.equal(leader(ranking({ "": usage(26, 0, 1), claude: usage(0, 0, 2) })), null);
  assert.equal(leader(ranking({})), null);
});

test("the winner is deterministic for ties and independent of the cover", () => {
  const totals = { "gemini-4-neon": usage(100, 10, 3), "gpt-5.6-sol": usage(90, 20, 4) };
  assert.equal(leader(ranking(totals)).icon, "openai");
  assert.deepEqual(
    leader(ranking(totals)),
    leader(ranking(Object.fromEntries(Object.entries(totals).reverse()))),
  );
  assert.equal(modelIcon("gpt-5-codex"), "codex");
  assert.equal(modelIcon("gemini-4-neon"), "gemini");
  assert.equal(modelIcon("mimo-v2-pro"), "xiaomimimo");
  assert.equal(modelIcon("unknown"), null);
});
