<p align="center">
  <img src="docs/logo-ghost-wave-effect.svg" alt="Reasonix" width="360"/>
</p>

> [!WARNING]
> **这是 Reasonix 的个人 fork，不是上游项目。**
>
> 上游已于 2026-11-12 停止维护，v2.61.0 是最后一个发布版本。
> 本 fork 不发布二进制、安装包、npm / Homebrew 包、编辑器扩展，
> 没有发布渠道和技术支持，也不承诺安全响应。
>
> 请自行从源码构建，并审查你运行的东西。
> 背景见[上游公告](https://github.com/esengine/DeepSeek-Reasonix/issues/15109)。

<p align="center">
  <a href="./README.md">English</a>
  &nbsp;·&nbsp;
  <strong>简体中文</strong>
  &nbsp;·&nbsp;
  <a href="./docs/GUIDE.zh-CN.md">指南</a>
  &nbsp;·&nbsp;
  <a href="./docs/ACP.md">ACP</a>
  &nbsp;·&nbsp;
  <a href="./docs/EXTENSIONS.md">扩展开发</a>
  &nbsp;·&nbsp;
  <a href="./docs/SPEC.md">规格</a>
</p>

<br/>

<p align="center"><strong>开源 · MIT · 程序跑在你电脑上，模型自选</strong></p>
<h3 align="center">终端、桌面、浏览器、编辑器里都能用的 AI 编程助手。</h3>
<p align="center">它会读你的项目、改文件、跑命令和测试。每一步先问你，或在你划定的范围内自己做，由你选；它用编辑工具改过的文件可以退回去。</p>
<p align="center"><a href="https://github.com/esengine/DeepSeek-Reasonix">esengine/DeepSeek-Reasonix</a> 的个人 fork，停在上游 v2.61.0。</p>

<br/>

## 它是什么

Reasonix 是一个开源的 AI 编程助手。程序跑在你的电脑上；AI 模型是你自己配置的服务，它读到的内容会发给这个服务。你用大白话描述任务，它在你选的项目文件夹里读代码、改文件、跑命令和测试，每一步都摆给你看。

模型你自己选：内置 DeepSeek 预设，其他兼容 OpenAI 接口的服务填一条配置就行，费用直接付给模型服务商。

## 你能得到什么

- **读、改、跑**：读你的项目、改文件、跑测试和命令，都在你选的项目文件夹里。
- **权限分档**：每次都问你，或让日常操作自动放行；你设的禁止规则始终有效。想先看方案，就开计划模式，批准后它才动手。
- **可回退**：改文件前先存快照，按对话轮次回退，不碰 git 历史。只覆盖编辑工具改的文件，命令行命令造成的改动不在内。

## 安装

本 fork 不发布任何成品：没有桌面安装包、npm 包、Homebrew tap，也没有编辑器扩展。
请自行构建你要运行的东西。

### CLI

需要 **Go 1.26+**。模块固定了 `toolchain`，保持 `GOTOOLCHAIN=auto` 即可让 Go
自动下载对应工具链，也可以手动安装。

```sh
git clone https://github.com/hamfreebird/DeepSeek-Reasonix.git
cd DeepSeek-Reasonix
make build      # -> bin/reasonix(.exe)
make cross      # -> dist/（darwin|linux|windows × amd64|arm64）
```

### Studio（桌面端）

Studio 的前端还需要 **Node 24+ 与 pnpm 10**（`npm install -g pnpm@10`）。

```sh
make studio
```

各平台的 webview 依赖和 Linux 构建标签见 [Studio 构建指南](desktop/README.md#prerequisites)。

## 快速开始

### CLI / TUI

```sh
bin/reasonix setup                # 配置 provider 和模型
bin/reasonix                      # 启动交互式会话
bin/reasonix run "把 main.go 里的 TODO 实现掉"
```

需要项目指令时，可在交互式会话中运行 `/init`。

CLI 进阶用法和详细配置见 **[CLI 命令参考](./docs/CLI.zh-CN.md)**、
**[指南](./docs/GUIDE.zh-CN.md)** 和
**[配置路径](./docs/CONFIG_PATHS.md)**。

## 四种用法

- **桌面应用（Studio）**：由 `desktop/` 构建的图形界面。
- **终端**：全屏文字界面，也能用 `reasonix run "任务"` 在脚本里运行。
- **浏览器**：`reasonix web` 在本机打开网页界面。
- **编辑器**：任何支持 ACP（Agent Client Protocol，编辑器接入某个 AI 助手的通用约定）的编辑器，可连接 `reasonix acp`。上游的 VS Code 扩展不由本 fork 发布或支持。

四种用法背后是同一套程序。下面的内容写给进阶用户和贡献者。

## 在 DeepSeek Harness 里使用

DeepSeek Harness（`dsh`）可以通过 ACP 把任务交给 Reasonix 作为子智能体去做。本 fork
带有插件索引：

1. 在运行 `dsh` 的机器上先运行 `bin/reasonix setup`。在 DSH 网页界面打开“自定义插件市场”（插件，更多），再到 Discover 页添加这个索引：`https://raw.githubusercontent.com/hamfreebird/DeepSeek-Reasonix/studio/integrations/dsh-plugin/market-index.json`
2. 从中安装“Reasonix subagent”。
3. 打开这个插件的页面，把它的开关打开。关着的时候模型没有 `reasonix` 工具，可能改在自己的 shell 里直接运行 `reasonix -p`，看起来像委派，其实不是。

配置细节、权限策略和限制见 [在 DeepSeek Harness 中使用 Reasonix](./docs/DSH.md)。

## 版本

本 fork 只跟踪上游的 `studio` 分支（Reasonix 2.x），停在 v2.61.0。它不包含上游的
1.x 版本线、npm 包、Homebrew tap 或桌面端下载，也没有发布计划。

- [从 1.x 迁移到 2.x](./docs/MIGRATING.md)：上游存档。
- [2.x 路线图](./docs/ROADMAP.md)：上游存档，本 fork 不承诺其中的时间表。

## 特性

以下是写给进阶用户的技术要点。

- **配置驱动**：provider、agent、启用的工具、插件全部在 `reasonix.toml` 中声明，
  内核无硬编码模型。
- **多模型 · 可组合**：DeepSeek 作为预设内置；任何 OpenAI 兼容
  端点都只是一条配置。可选让两个模型协同（执行器 + 规划器），各自独立、缓存稳定的 session。
- **插件驱动**：MCP server 提供工具、提示词和资源；Extension Protocol v1
  Sidecar 还可以拦截运行时事件、提供 Provider 与结构化 UI，并通过版本化插件包分发。
- **缓存友好的上下文维护**：启动时注入稳定的环境摘要；旧工具输出会先 snip/prune，
  再进入摘要 compaction；内置工具 schema 合约有文档和回归测试保护。
- **零摩擦分发**：`CGO_ENABLED=0` 单二进制；一条命令交叉编译到六个目标平台。
  产物是完全自包含的静态二进制——目标机器上除二进制本身外无需安装任何东西。

## 上游服务

本 fork 不运营任何上游服务。应用内账户、反馈、扩展市场、远程设备分享、崩溃上报和
自动更新都指向随上游停服而失效的端点；请视为不可用，以源码构建为准。

## 自我迭代

本 fork 可以重新构建并切换自己的 CLI，无需替换正在运行的二进制：

```sh
reasonix self build          # 构建当前目录到版本化目录
reasonix self switch latest  # 下一次轮询时 supervisor 重启子进程
reasonix self run            # 用 supervisor 托住当前构建
make selfdev                 # 构建 + 激活 + 托管，一步完成
reasonix dev --base HEAD     # 隔离的 worktree、HOME、构建存储与端口
```

设置 → 账号与关于 → 自我迭代 会显示当前构建，并可直接构建、切换、回滚。
每个 `dev` 会话拥有独立 worktree、私有 `REASONIX_HOME` 和端口，不影响并行项目。
切换时子进程带 `-c` 重启，被中断的会话会恢复。

切换不会改变 provider 可见前缀：`internal/assembly/boot` 的 effect test 守住这条边界。

`reasonix self workspace start` 会把当前 checkout 作为本机 remote 打开成 Studio
标签页，迭代就在普通会话里进行。详见 [docs/SELFDEV.md](./docs/SELFDEV.md)。

## 文档

- **开始使用：** [指南](./docs/GUIDE.zh-CN.md) ·
  [CLI 命令参考](./docs/CLI.zh-CN.md) · [配置路径](./docs/CONFIG_PATHS.md) ·
  [ACP 编辑器接入](./docs/ACP.md) · [在 DeepSeek Harness 中使用](./docs/DSH.md)
- **功能与排障：** [子智能体 Profile](./docs/SUBAGENT_PROFILES.md) ·
  [Context Engine v2](./docs/SESSION_MEMORY_RETRIEVAL.md) ·
  [能力诊断](./docs/CAPABILITY_DIAGNOSTICS.md) ·
  [恢复与安全模式](./docs/RECOVERY.md) ·
  [Checkpoints 与 rewind](./docs/CHECKPOINTS.md)
- **Agent 预设：** [会话级组合](./docs/AGENT_COMPOSITIONS.zh.md)
- **工程与迁移：** [规格](./docs/SPEC.md) ·
  [任务合约与暂停策略](./docs/TASK_CONTRACT.md) ·
  [工具合约](./docs/TOOL_CONTRACT.md) ·
  [上游迁移存档](./docs/MIGRATING.md) ·
  [上游路线图存档](./docs/ROADMAP.md)
- **扩展开发：** [扩展概览](./docs/EXTENSIONS.md) ·
  [插件包与 Manifest v1](./docs/PLUGIN_PACKAGES.md) ·
  [Extension Protocol](./docs/EXTENSION_PROTOCOL.md) ·
  [Go SDK 与 starter](./sdk/go/README.md)

## 致谢

Reasonix 由上游贡献者设计和实现。本 fork 在 MIT 协议下保留他们的工作，作者信息
记录在提交历史中。项目 logo 和开场视频由
[Bernardxu123](https://github.com/Bernardxu123) 设计。

---

<p align="center">
  <sub>MIT —— 见 <a href="./LICENSE">LICENSE</a></sub>
</p>
