<h1 align="center">AgentYear</h1>

<p align="center"><a href="README.md">简体中文</a> · <strong>English</strong></p>

<p align="center">
  <strong>Your AI coding year in review</strong><br>
  See your token usage, top models, and busiest hours across Claude Code, Codex, and Google Antigravity on one shareable card.
</p>

<p align="center">Runs locally · No sign-in · Merge records from Mac and Windows</p>

<p align="center">
  Download &nbsp;<a href="https://github.com/JASON-QWeb/AgentYear/releases/download/v0.1.1/AgentYear-0.1.1-universal.dmg"><strong>macOS</strong></a> ·
  <a href="https://github.com/JASON-QWeb/AgentYear/releases/download/v0.1.1/AgentYear-0.1.1-windows-x64-setup.exe"><strong>Windows installer</strong></a> ·
  <a href="https://github.com/JASON-QWeb/AgentYear/releases/download/v0.1.1/AgentYear-0.1.1-windows-x64.exe" title="Portable edition for Windows x64">Portable</a>
</p>

[![Sample year-in-review card showing model usage, busiest hour, prompt count, and active days](docs/images/en/share.png)](docs/images/en/share.png)

<p align="center">
  <a href="docs/images/en/spend.png"><img src="docs/images/en/spend.png" width="32%" alt="Estimated cost per model in US dollars at API rates"></a>
  <a href="docs/images/en/models.png"><img src="docs/images/en/models.png" width="32%" alt="Token usage by model"></a>
  <a href="docs/images/en/machines.png"><img src="docs/images/en/machines.png" width="32%" alt="Usage on Mac and Windows compared"></a>
</p>

<p align="center"><sub>Sample data. Pick a year and click Start. On the last page, save your card or click Export all to get a ZIP with one PNG per slide.</sub></p>

<details>
<summary>Installation and first use</summary>

Download the desktop app from [JASON-QWeb/AgentYear Releases](https://github.com/JASON-QWeb/AgentYear/releases/latest). No terminal commands required.

- **macOS 14+** (Apple Silicon or Intel) — Open the DMG and drag the app to Applications.
- **Windows 10 / 11 x64** — After installation, launch AgentYear from the Start menu, or run the portable version directly. Windows may show an unknown publisher warning.

AgentYear uses your system language by default. You can switch between English and Chinese on the home screen. If AgentYear finds no records, click **Add folder** and select your log folder.

[Release notes and checksums](https://github.com/JASON-QWeb/AgentYear/releases/tag/v0.1.1)

</details>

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

AgentYear reads local records from Claude Code, Codex, DeepSeek, T3 Code, Orca, Antigravity, and Kiro.

To import a Grok Build usage CSV, make sure it includes the `Date`, `Model`, `Total Tokens`, `Output Tokens`, and `Cache Read` columns.

<details>
<summary>More tools and how usage is counted</summary>

- **Workspaces and editors** include PP Code, Grok Build, VS Code, Cline, Roo Code, and Kilo Code.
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

Some local records include prompts without token counts. AgentYear only counts tokens reported in your logs. If your logs are stored elsewhere, click **Add folder** and select the folder that contains them.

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
