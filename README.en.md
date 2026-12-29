<h1 align="center">AgentYear · Your AI coding year in review</h1>

<p align="center"><a href="README.md">简体中文</a> · <strong>English</strong></p>

<p align="center">
  Turn a year of token usage in Claude Code, Codex, and Google Antigravity into one shareable card.
</p>

<p align="center">Runs locally · No sign-in · Combine records from Mac and Windows</p>

<p align="center"><a href="https://github.com/JASON-QWeb/AgentYear/releases/latest"><strong>Download</strong></a> · <a href="#terminal-install"><strong>Terminal install</strong></a></p>

[![AgentYear sample card showing the model with the most tokens, busiest hour, prompt count, and active days](docs/images/en/share.png)](docs/images/en/share.png)

<p align="center">
  <a href="docs/images/en/spend.png"><img src="docs/images/en/spend.png" width="32%" alt="Estimated cost per model in US dollars at API rates"></a>
  <a href="docs/images/en/models.png"><img src="docs/images/en/models.png" width="32%" alt="Token usage by model"></a>
  <a href="docs/images/en/machines.png"><img src="docs/images/en/machines.png" width="32%" alt="Usage on Mac and Windows compared"></a>
</p>

<p align="center"><sub>Sample data. Pick a year and click Start. Save the final card as a PNG or export all pages as a ZIP.</sub></p>

## Terminal install

```sh
npx @jasonqweb/agentyear
```

```sh
brew install --cask jason-qweb/tap/agentyear
```

## Supported tools

<p>
  <img src="docs/icons/codex.svg" height="24" alt="Codex">
  <img src="docs/icons/claudecode.svg" height="24" alt="Claude Code">
  <img src="docs/icons/deepseek.svg" height="24" alt="DeepSeek">
  <img src="docs/icons/t3code.svg" height="24" alt="T3 Code">
  <img src="docs/icons/orca.svg" height="24" alt="Orca">
  <img src="docs/icons/antigravity.svg" height="24" alt="Antigravity">
  <img src="docs/icons/kiro.svg" height="24" alt="Kiro">
</p>

AgentYear reads local records from Claude Code, Codex, DeepSeek, T3 Code, Orca, Google Antigravity, Kiro, and Grok Build.

<details>
<summary>More tools and how usage is counted</summary>

- **Workspaces and editors** include PP Code, VS Code, Cline, Roo Code, and Kilo Code.
- **Coding assistants** include OpenCode, GitHub Copilot, Qoder, CodeBuddy, ZCode, Factory Droid, OpenClaw, Pi, and more.
- **Orca** sessions that run Codex or Claude Code locally may count toward the original assistant. For remote sessions, export the records on the computer where they ran.

AgentYear counts only local records it recognizes. The share card ranks models by total input and output tokens. If no token counts are available for the year, it uses prompt counts instead. Each day's top model is the one that received the most prompts that day.

</details>

## FAQ

### How do I combine token usage from Mac and Windows?

1. Open AgentYear on each of your other computers and click **Export CSV**. Transfer the files to the computer where you want to create your report.
2. Click **Import CSV** and select one or more files. Duplicate records count only once.
3. **Export the CSV again before quitting** so you can import the combined records next time.

If a computer name is missing, skip it or enter a nickname. AgentYear saves nicknames locally and includes them in future CSV exports.

### Why do I see prompts but no token counts?

Some logs only record prompts. AgentYear counts tokens only when the logs provide them. If your logs are elsewhere, click **Add folder**.

### Does the cost estimate match my bill?

AgentYear estimates costs using API rates for each model. Subscriptions, included usage, and discounts can change what you pay. Check your provider’s invoice for the actual charge.

## Privacy and data

AgentYear processes conversations on your computer. **Use the share card on the last page for public posts.** It hides computer names. Review the other slides before sharing the full set.

CSV files include timestamps, sources, models, usage, computer names, and anonymous IDs. They omit conversation text, titles, and project paths.

<details>
<summary><strong>Build from source</strong></summary>

You need Go 1.26+ and Node.js 22.18+. Run `npm ci` in the project root, then follow the steps for your platform.

- **macOS** — Install the Xcode Command Line Tools, then run `make test` and `make dmg`.
- **Windows x64** — Add `gcc` and `windres` from MinGW-w64 and `makensis` from NSIS to your PATH, then run `npm run build:windows`.

You'll find the packages in `release/`. You can also build the Windows version on macOS with MinGW-w64 and NSIS installed.

</details>

---

[MIT](LICENSE) · Year-in-review components by T3 Tools · [Lobe Icons](web/LobeIcons.LICENSE)
