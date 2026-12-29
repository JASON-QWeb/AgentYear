# AgentYear · 你和 Agent 的年度回顾

今年你给 AI 编程助手发了多少条提示词？哪个模型用了最多 Token？AgentYear 从这台电脑上的会话记录生成年度回顾，还能把 Mac 和 Windows 的记录合成一张分享卡。无需登录，对话在本机处理。

**[下载 macOS 版](https://github.com/JASON-QWeb/AgentYear/releases/download/v0.1.0/AgentYear-0.1.0-universal.dmg)** · **[下载 Windows 安装版](https://github.com/JASON-QWeb/AgentYear/releases/download/v0.1.0/AgentYear-0.1.0-windows-x64-setup.exe)** · [Windows 便携版](https://github.com/JASON-QWeb/AgentYear/releases/download/v0.1.0/AgentYear-0.1.0-windows-x64.exe) · [版本说明与校验值](https://github.com/JASON-QWeb/AgentYear/releases/tag/v0.1.0)

打开应用，等扫描结束，选年份，点 **开始**。在末页选择深色或浅色，点 **保存** 就能得到 PNG。

[![年度分享卡，展示 Token 用量最高的模型、月度变化、提示词数、活跃日和最忙时段](docs/images/share.png)](docs/images/share.png)

<p>
  <a href="docs/images/home.png"><img src="docs/images/home.png" width="32%" alt="首页汇总全年用量，右上角切换语言和年份"></a>
  <a href="docs/images/models.png"><img src="docs/images/models.png" width="32%" alt="按输入与输出 Token 之和查看模型排名"></a>
  <a href="docs/images/machines.png"><img src="docs/images/machines.png" width="32%" alt="对比 MacBook Pro 和 Windows PC 的用量"></a>
</p>

以上均为示例数据，点击图片可放大。

## 第一次打开

- **macOS 14 及以上** 支持 Apple Silicon 和 Intel。打开 DMG，把应用拖进「应用程序」。GitHub 发布的 DMG 使用 Developer ID 签名并通过 Apple 公证。
- **Windows 10 / 11 x64** 需要 [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)。安装版会创建开始菜单快捷方式，便携版可直接运行。两个 EXE 均未签名，系统可能提示未知发布者。
- **语言** 默认跟随系统。中文系统显示简体中文，其余显示英文。首页右上角可选「简体中文」「English」或「跟随系统」。

没有找到会话时，点 **添加目录** 选择日志文件夹，或导入其他电脑的 CSV。点 **数据明细** 可核对来源、模型和缺失记录。

## 合并多台电脑

1. 在其他电脑上点 **导出 CSV**，文件包含全部年份。
2. 在汇总电脑上点 **导入其他电脑的 CSV**，可以一次选择多份。相同事件只计一次。
3. 如果缺少电脑名称，填写昵称后点 **保存并导入**。应用会在本机记住名称，原文件保持不变。选 **暂不命名** 也会计入总用量。
4. 合并结果只保留到退出。要留存结果，请在退出前再导出一次 CSV。

CSV 包含时间、来源、模型、用量、电脑名称和匿名标识，不含对话正文、标题或项目路径。自填昵称也会随 CSV 导出。公开分享建议使用末页的 PNG，它不显示电脑名称。

## 哪些记录能读到

- **编程助手** 包括 Codex、Claude Code、Gemini CLI、Antigravity、OpenCode、DeepSeek、GitHub Copilot、Qoder、CodeBuddy、ZCode、Factory Droid、OpenClaw 和 Pi。
- **Orca** 支持本地托管的 Codex 和 Claude Code 历史。与命令行共用的会话可能显示为原始助手。远程主机上的会话需要先在对应电脑导出。
- **工作台和编辑器** 支持 T3 Code、PP Code、Cursor、VS Code 对话及兼容编辑器中的 Cline、Roo Code、Kilo Code 等扩展记录。Cursor 也可以导入用量 CSV。

只统计可识别的本地记录。没有 Token 字段时只计提示词。分享卡按输入与输出 Token 之和选出用量最高的已识别模型，缺少全年用量时改按提示词数。每日主力模型按当天提示词数计算。

## 从源码构建

需要 Go 1.26+ 和 Node.js 22.18+。首次准备依赖需要网络或本地缓存。

**macOS** 安装 Xcode 命令行工具后运行以下命令。

```sh
npm ci
make test
make dmg
```

**Windows x64** 将 MinGW-w64 的 `gcc`、`windres` 和 NSIS 的 `makensis` 加入 PATH 后运行以下命令。

```sh
npm ci
npm run build:windows
```

两端的安装包都在 `release/`。在 macOS 上安装 MinGW-w64 和 NSIS 后也能运行 Windows 构建命令。

## 许可

项目采用 [MIT 许可证](LICENSE)。年度回顾组件沿用 T3 Tools 的 MIT 授权代码。模型图标来自 [Lobe Icons](https://github.com/lobehub/lobe-icons)，见[图标许可](web/LobeIcons.LICENSE)。
