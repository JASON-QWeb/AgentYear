<h1 align="center">AgentYear</h1>

<p align="center">
  <strong>你和 AI 编程助手的年度回顾</strong><br>
  把一年的 Token 用量、常用模型和活跃时段做成一张分享卡。
</p>

<p align="center">本地生成 · 无需登录 · 跨设备合并</p>

<p align="center">
  下载 &nbsp;<a href="https://github.com/JASON-QWeb/AgentYear/releases/download/v0.1.0/AgentYear-0.1.0-universal.dmg"><strong>macOS 版</strong></a> ·
  <a href="https://github.com/JASON-QWeb/AgentYear/releases/download/v0.1.0/AgentYear-0.1.0-windows-x64-setup.exe"><strong>Windows 安装版</strong></a> ·
  <a href="https://github.com/JASON-QWeb/AgentYear/releases/download/v0.1.0/AgentYear-0.1.0-windows-x64.exe" title="Windows x64 便携版">便携版</a>
</p>

[![年度分享卡示例，展示模型用量、最忙时段、提示词数和活跃天数](docs/images/share.png)](docs/images/share.png)

<p align="center">
  <a href="docs/images/home.png"><img src="docs/images/home.png" width="32%" alt="首页选择年份和语言"></a>
  <a href="docs/images/models.png"><img src="docs/images/models.png" width="32%" alt="各模型的 Token 用量"></a>
  <a href="docs/images/machines.png"><img src="docs/images/machines.png" width="32%" alt="Mac 和 Windows 的用量对比"></a>
</p>

<p align="center"><sub>图为示例数据。选年份，点「开始」，在末页保存 PNG。</sub></p>

## 批量导出图片

使用本仓库的源码构建版，选好年份后点「开始」，在回顾**最后一页**点 **导出全部图片**，选一次保存位置即可。上方的原版 0.1.0 安装包不含此功能。

- ZIP 内每页一张 PNG，按播放顺序编号。分享卡沿用末页选中的深色或浅色，点「保存」仍可只保存当前图片。
- 设备对比图用编号代替电脑名称。整套图片可能包含费用估算，公开分享前请检查要发布的页面。

<details>
<summary>安装与首次使用</summary>

- **macOS 14+** 支持 Apple Silicon 和 Intel。打开 DMG，将应用拖入「应用程序」。
- **Windows 10 / 11 x64** 安装后从开始菜单启动，便携版可直接运行。系统可能提示未知发布者。

默认跟随系统语言，首页可切换中英文。没找到记录时，点 **添加目录** 选择日志文件夹。

[版本说明与校验值](https://github.com/JASON-QWeb/AgentYear/releases/tag/v0.1.0)

</details>

## 支持的工具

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
<summary>更多工具与统计规则</summary>

- **工作台与编辑器**　PP Code、Cursor、VS Code、Cline、Roo Code、Kilo Code。也可导入 Cursor 用量 CSV。
- **编程助手**　OpenCode、GitHub Copilot、Qoder、CodeBuddy、ZCode、Factory Droid、OpenClaw、Pi 等。
- **Orca**　支持本地托管的 Codex 和 Claude Code 会话，可能归入原助手。远程记录需先在对应电脑导出。

仅统计可识别的本地记录。分享卡按输入与输出 Token 总量选出用量最高的模型，全年无用量数据时改按提示词数。每日主力模型按当天提示词数计算。

</details>

## 隐私与数据

对话只在本机处理。**公开分享请用 PNG**，卡片不显示电脑名称。

CSV 包含时间、来源、模型、用量、电脑名称和匿名标识，不含对话正文、标题或项目路径。

<details>
<summary>合并多台电脑的记录</summary>

1. 在其他电脑上点 **导出 CSV**，在本机点 **导入其他电脑的 CSV**，可多选。
2. 重复记录只计一次。缺少电脑名称时可跳过，也可填昵称。昵称保存在本机，随新 CSV 导出。
3. **退出前重新导出 CSV**，否则合并结果不会保留。

</details>

<details>
<summary><strong>从源码构建</strong></summary>

需要 Go 1.26+ 和 Node.js 22.18+。在项目根目录运行 `npm ci` 后，按平台构建。

- **macOS** 安装 Xcode 命令行工具，运行 `make test` 和 `make dmg`。
- **Windows x64** 将 MinGW-w64 的 `gcc`、`windres` 和 NSIS 的 `makensis` 加入 PATH，运行 `npm run build:windows`。

安装包在 `release/`。macOS 装好 MinGW-w64 和 NSIS 后也能构建 Windows 版。

</details>

---

[MIT](LICENSE) · 年度回顾组件来自 T3 Tools · [Lobe Icons](web/LobeIcons.LICENSE)
