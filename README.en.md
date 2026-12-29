<h1 align="center">AgentYear</h1>

<p align="center"><a href="README.md">简体中文</a> · <strong>English</strong></p>

<p align="center">
  <strong>Your year with AI coding assistants</strong><br>
  Share your token usage, top models, and busiest hours for the year in one card.
</p>

<p align="center">Generated locally · No sign-in required · Merge data across devices</p>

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

<p align="center"><sub>Sample data. Pick a year, click Start, then click Save on the last page to get a PNG.</sub></p>

<details>
<summary>Installation and first use</summary>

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

<details>
<summary>More tools and how usage is counted</summary>

- **Workspaces and editors** include PP Code, Cursor, VS Code, Cline, Roo Code, and Kilo Code. You can also import a Cursor usage CSV.
- **Coding assistants** include OpenCode, GitHub Copilot, Qoder, CodeBuddy, ZCode, Factory Droid, OpenClaw, Pi, and more.
- **Orca** sessions that run Codex or Claude Code locally may count toward the original assistant. For remote sessions, export the records on the computer where they ran.

AgentYear counts only local records it recognizes. The share card ranks models by total input and output tokens. If no token counts are available for the year, it uses prompt counts instead. Each day's top model is the one that received the most prompts that day.

</details>

## Privacy and data

AgentYear processes conversations on your computer. **Use the PNG for public sharing.** The card hides computer names.

CSV files include timestamps, sources, models, usage, computer names, and anonymous IDs. They omit conversation text, titles, and project paths.

<details>
<summary>Merge records from multiple computers</summary>

1. Click **Export CSV** on each of your other computers. On this computer, click **Import CSV**. You can select multiple files at once.
2. Duplicate records count only once. If a computer name is missing, skip it or enter a nickname. AgentYear saves nicknames locally and includes them in future CSV exports.
3. **Export the CSV again before quitting** to keep the merged records.

</details>

<details>
<summary><strong>Build from source</strong></summary>

You need Go 1.26+ and Node.js 22.18+. Run `npm ci` in the project root, then follow the steps for your platform.

- **macOS** — Install the Xcode Command Line Tools, then run `make test` and `make dmg`.
- **Windows x64** — Add `gcc` and `windres` from MinGW-w64 and `makensis` from NSIS to your PATH, then run `npm run build:windows`.

You'll find the packages in `release/`. You can also build the Windows version on macOS with MinGW-w64 and NSIS installed.

</details>

---

[MIT](LICENSE) · Year-in-review components by T3 Tools · [Lobe Icons](web/LobeIcons.LICENSE)
