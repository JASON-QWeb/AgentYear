<h1 align="center">AgentYear · AI 编程年度报告</h1>

<p align="center"><strong>简体中文</strong> · <a href="README.en.md">English</a></p>

<p align="center">
  把 Claude Code、Codex 和 Google Antigravity 的全年 Token 用量做成一张分享卡。
</p>

<p align="center">本地生成 · 无需登录 · 支持 Mac 和 Windows 跨设备合并</p>

<p align="center"><a href="https://github.com/JASON-QWeb/AgentYear/releases/latest"><strong>下载安装包</strong></a> · <a href="#终端安装"><strong>终端安装</strong></a></p>

[![AgentYear 年度分享卡示例，展示 Token 用量最高的模型、最忙时段、提示词数和活跃天数](docs/images/share.png)](docs/images/share.png)

<p align="center">
  <a href="docs/images/spend.png"><img src="docs/images/spend.png" width="32%" alt="按 API 价格估算的各模型费用（美元）"></a>
  <a href="docs/images/models.png"><img src="docs/images/models.png" width="32%" alt="各模型的 Token 用量"></a>
  <a href="docs/images/machines.png"><img src="docs/images/machines.png" width="32%" alt="Mac 和 Windows 的用量对比"></a>
</p>

<p align="center"><sub>示例数据。选年份，点「开始」，在末页保存 PNG 分享卡或导出全部图片（ZIP）。</sub></p>

## 终端安装

```sh
npx @jasonqweb/agentyear
```

```sh
brew install --cask jason-qweb/tap/agentyear
```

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

支持 Claude Code、Codex、DeepSeek、T3 Code、Orca、Google Antigravity、Kiro 和 Grok Build。

<details>
<summary>更多工具与统计规则</summary>

- **工作台与编辑器**　PP Code、VS Code、Cline、Roo Code、Kilo Code。
- **编程助手**　OpenCode、GitHub Copilot、Qoder、CodeBuddy、ZCode、Factory Droid、OpenClaw、Pi 等。
- **Orca**　支持本地托管的 Codex 和 Claude Code 会话，可能归入原助手。远程记录需先在对应电脑导出。

仅统计可识别的本地记录。分享卡按输入与输出 Token 总量选出用量最高的模型，全年无用量数据时改按提示词数。每日主力模型按当天提示词数计算。

</details>

## 常见问题

### 怎么合并 Mac 和 Windows 上的 Token 用量？

1. 在其他电脑上分别打开 AgentYear，点 **导出 CSV**，把文件传到生成报告的电脑上。
2. 点 **导入其他电脑的 CSV**，可一次选多个文件。重复记录只计一次。
3. **退出前重新导出 CSV**，以便下次导入合并后的记录。

如果缺少电脑名称，可以跳过或填昵称。昵称保存在本机，随新 CSV 导出。

### 为什么有提示词记录，却看不到 Token 用量？

有些日志只记录了提示词，AgentYear 无法从中还原 Token 用量。如果还有其他日志，点 **添加目录** 选择对应文件夹。

### 报告里的费用是我实际支付的金额吗？

费用按模型的 API 单价估算。订阅费、套餐额度和折扣都会影响实际付款金额，请以服务商账单为准。

## 隐私与数据

对话只在本机处理。**公开分享建议用末页的分享卡**，卡片不显示电脑名称。分享整套图片前，请检查各页内容。

CSV 包含时间、来源、模型、用量、电脑名称和匿名标识，不含对话正文、标题或项目路径。

<details>
<summary><strong>从源码构建</strong></summary>

需要 Go 1.26+ 和 Node.js 22.18+。在项目根目录运行 `npm ci` 后，按平台构建。

- **macOS** 安装 Xcode 命令行工具，运行 `make test` 和 `make dmg`。
- **Windows x64** 将 MinGW-w64 的 `gcc`、`windres` 和 NSIS 的 `makensis` 加入 PATH，运行 `npm run build:windows`。

安装包在 `release/`。macOS 装好 MinGW-w64 和 NSIS 后也能构建 Windows 版。

</details>

---

[MIT](LICENSE) · 年度回顾组件来自 T3 Tools · [Lobe Icons](web/LobeIcons.LICENSE)
