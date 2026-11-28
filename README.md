<p align="center">
  <img src="docs/logo-ghost-wave-effect.svg" alt="Reasonix" width="360"/>
</p>

> [!WARNING]
> **This is a personal fork of Reasonix, not the upstream project.**
>
> Upstream development stopped on 2026-11-12; v2.61.0 was its final release.
> This fork publishes no binaries, installers, npm or Homebrew packages, editor
> extension, release channel or support desk, and promises no security response.
>
> Build from source and review what you run. Background:
> [upstream announcement](https://github.com/esengine/DeepSeek-Reasonix/issues/15109).

<p align="center">
  <strong>English</strong>
  &nbsp;·&nbsp;
  <a href="./README.zh-CN.md">简体中文</a>
  &nbsp;·&nbsp;
  <a href="./docs/GUIDE.md">Guide</a>
  &nbsp;·&nbsp;
  <a href="./docs/ACP.md">ACP</a>
  &nbsp;·&nbsp;
  <a href="./docs/EXTENSIONS.md">Extensions</a>
  &nbsp;·&nbsp;
  <a href="./docs/SPEC.md">Spec</a>
</p>

<br/>

<p align="center"><strong>Open source · MIT · runs on your computer, model of your choice</strong></p>
<h3 align="center">An open-source coding agent for your terminal, desktop, browser and editor.</h3>
<p align="center">It reads your project, edits files and runs commands and tests. Have it ask before each step, or work on its own within limits you set. Files its edit tools changed can be rewound.</p>
<p align="center">A personal fork of <a href="https://github.com/esengine/DeepSeek-Reasonix">esengine/DeepSeek-Reasonix</a>, frozen at upstream v2.61.0.</p>

<br/>

## What it is

Reasonix is an open-source AI coding assistant. The program runs on your computer; the AI model is a service you configure, which receives what it reads. You describe a task in plain language; it reads code, edits files and runs commands and tests inside the project folder you choose, and shows you each step.

You pick the model: a DeepSeek preset is built in, any OpenAI-compatible service is one config entry, and you pay the model provider directly.

## What you get

- **Read, edit, run.** It reads code, edits files and runs tests and commands, all inside your project folder.
- **Permission levels.** Have it ask every time, or let everyday actions run on their own; your forbid rules always hold. To see the approach first, use plan mode: it starts work only once you approve.
- **Rewind.** A file is saved before it changes, so you can rewind by conversation turn without touching your git history. Only files its edit tools changed are covered, not what a shell command did.

## Install

Nothing is published from this fork: no desktop installer, no npm package, no
Homebrew tap, no editor extension. Build what you run.

### CLI

Requires **Go 1.26+**. The module pins a `toolchain` directive; keep
`GOTOOLCHAIN=auto` so Go downloads that version, or install it yourself.

```sh
git clone https://github.com/hamfreebird/DeepSeek-Reasonix.git
cd DeepSeek-Reasonix
make build      # -> bin/reasonix(.exe)
make cross      # -> dist/ (darwin|linux|windows × amd64|arm64)
```

### Studio (desktop)

Studio additionally requires **Node 24+ and pnpm 10**
(`npm install -g pnpm@10`) for the frontend.

```sh
make studio
```

Platform webview dependencies and Linux build tags are in the
[Studio build guide](desktop/README.md#prerequisites).

## Quick start

### CLI / TUI

```sh
bin/reasonix setup                # configure a provider and model
bin/reasonix                      # start an interactive session
bin/reasonix run "implement the TODOs in main.go"
```

In an interactive session, run `/init` when you want Reasonix to create project
instructions.

For advanced CLI usage and configuration, see the **[CLI reference](./docs/CLI.md)**,
**[Guide](./docs/GUIDE.md)**, and
**[configuration paths](./docs/CONFIG_PATHS.md)**.

## Four ways to use it

- **Desktop app (Studio).** A graphical app built from `desktop/`.
- **Terminal.** A full-screen text interface; `reasonix run "task"` also works in scripts.
- **Browser.** `reasonix web` opens a web interface on your own machine.
- **Editor.** Any editor that supports ACP (Agent Client Protocol, a common way for an editor to connect to an AI assistant) can connect to `reasonix acp`. The upstream VS Code extension is not published or supported by this fork.

All four are the same program underneath. What follows is for advanced users and contributors.

## Use it from DeepSeek Harness

DeepSeek Harness (`dsh`) can hand a task to Reasonix as a subagent over ACP. This
fork carries the plugin index at:

1. Run `bin/reasonix setup` on the machine that runs `dsh`. In the DSH Web UI turn
   on Custom plugin markets (Plugins, More) and add this index in the Discover
   tab: `https://raw.githubusercontent.com/hamfreebird/DeepSeek-Reasonix/studio/integrations/dsh-plugin/market-index.json`
2. Install "Reasonix subagent" from it.
3. Open the plugin's page and turn its switch on. While it is off the model has no `reasonix` tool and may run `reasonix -p` in its own shell, which looks like a delegation and is not one.

Setup details, the permission policy and limits are in [Using Reasonix from DeepSeek Harness](./docs/DSH.md).

## Versions

This fork tracks the upstream `studio` branch (Reasonix 2.x) at v2.61.0 only. It
does not carry the upstream 1.x line, npm package, Homebrew tap or desktop
download, and it has no release schedule.

- [Moving from 1.x to 2.x](./docs/MIGRATING.md) — upstream archive.
- [2.x roadmap](./docs/ROADMAP.md) — upstream archive; no schedule here.

## Features

Technical highlights for advanced users.

- **Config-driven.** Providers, the agent, enabled tools, and plugins are all
  declared in `reasonix.toml`. No hardcoded models.
- **Multi-model & composable.** DeepSeek ships as a preset; any
  OpenAI-compatible endpoint is a config entry, not new code. Optionally run
  two models together (executor + planner) in separate, cache-stable sessions.
- **Plugin-driven.** MCP servers contribute tools, prompts, and resources;
  Extension Protocol v1 sidecars can also intercept runtime events, contribute
  Providers and structured UI, and ship versioned plugin packages.
- **Cache-aware context maintenance.** Startup injects a small stable environment
  summary, stale tool output is snipped/pruned before summary compaction, and the
  built-in tool schema contract is documented for regression review.
- **Zero-friction distribution.** `CGO_ENABLED=0` single binary; cross-compile
  to six targets with one command. The result is a fully self-contained static
  binary — nothing to install on the target machine beyond the binary itself.

## Upstream services

This fork runs no upstream service. In-app accounts, feedback, the extension
market, remote device sharing, crash reporting and self-update all target
endpoints that stopped with upstream; treat them as unavailable and build from
source instead.

## Self-development

This fork can rebuild and switch its own CLI without replacing a running binary:

```sh
reasonix self build          # build this checkout into a versioned directory
reasonix self switch latest  # supervisor restarts the child on its next poll
reasonix self run            # keep a supervisor over the active build
make selfdev                 # build + activate + supervise in one step
reasonix dev --base HEAD     # isolated worktree, home, build store and port
```

Settings → About → Self-development shows the active build and can build,
switch and roll back from the Studio window.

Each `dev` session owns a git worktree, a private `REASONIX_HOME` and a port,
so parallel projects stay untouched.

A switch restarts the child with `-c`, so the interrupted session resumes. It
does not change the provider-visible prefix: the
`internal/assembly/boot` effect test holds that boundary.

`reasonix self workspace start` opens this checkout as a local remote pane in
Studio, so iteration happens in a normal conversation. See
[docs/SELFDEV.md](./docs/SELFDEV.md).

## Documentation

- **Getting started:** [Guide](./docs/GUIDE.md) · [CLI reference](./docs/CLI.md) ·
  [Configuration paths](./docs/CONFIG_PATHS.md) · [ACP editor integration](./docs/ACP.md) ·
  [Use from DeepSeek Harness](./docs/DSH.md)
- **Features & troubleshooting:** [Subagent profiles](./docs/SUBAGENT_PROFILES.md) ·
  [Context Engine v2](./docs/SESSION_MEMORY_RETRIEVAL.md) ·
  [Capability diagnostics](./docs/CAPABILITY_DIAGNOSTICS.md) ·
  [Recovery and updates](./docs/RECOVERY.md) ·
  [Checkpoints & rewind](./docs/CHECKPOINTS.md)
- **Agent presets:** [Session Agent compositions](./docs/AGENT_COMPOSITIONS.md)
- **Engineering & migration:** [Spec](./docs/SPEC.md) ·
  [Task contracts & pause policy](./docs/TASK_CONTRACT.md) ·
  [Tool contract](./docs/TOOL_CONTRACT.md) ·
  [Upstream migration archive](./docs/MIGRATING.md) ·
  [Upstream roadmap archive](./docs/ROADMAP.md)
- **Extension development:** [Skills](./docs/SKILLS.md) · [Extensions](./docs/EXTENSIONS.md) ·
  [Plugin packages and Manifest v1](./docs/PLUGIN_PACKAGES.md) ·
  [Extension Protocol](./docs/EXTENSION_PROTOCOL.md) ·
  [Go SDK and starter](./sdk/go/README.md)

## Acknowledgments

Reasonix was designed and built upstream by its contributors. This fork keeps
their work under the MIT license, and the commit history carries the authorship.
The project logo and intro video were designed by
[Bernardxu123](https://github.com/Bernardxu123).

---

<p align="center">
  <sub>MIT — see <a href="./LICENSE">LICENSE</a></sub>
</p>
