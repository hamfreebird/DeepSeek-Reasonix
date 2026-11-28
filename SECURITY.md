# Security Policy

## Supported Versions

This fork publishes no releases and offers no security support. Upstream
development ended on 2026-11-12; v2.61.0 was its last release. No version or
branch of this tree is covered by a security response commitment.

## Reporting a Vulnerability

There is no private reporting channel here and no maintainer response promise.
If you believe you found a vulnerability, assess and fix it in your own fork, or
report it to whoever operates the build you use. Do not send secrets, crash
dumps or exploit details to this repository's public issues.

## Security Boundaries

Reasonix is a local coding agent. Many features intentionally operate on the
user's local machine and workspace, including file reads, file writes, shell
commands, MCP plugins, language servers, bot sessions, and model-provider
requests. A finding is security-relevant when it crosses a supported boundary or
bypasses an explicit guard.

Supported boundaries include:

- Workspace confinement for file operations that are documented or implemented
  as workspace-scoped.
- Permission checks for tool calls, shell commands, file writes, and approvals.
- Sandbox behavior for built-in shell execution where the platform supports it.
- Secret handling for provider keys, bot credentials, OAuth tokens, plugin
  headers, and credential-store fallback files.
- HTTP `serve` protections, including the default per-launch token, the launch
  token every state-changing request requires when authentication is opted
  out, localhost binding assumptions, JSON-only state-changing requests, and
  CORS restrictions.
- Desktop and bot session isolation, including per-workspace session metadata
  and configured bot allowlists.
- Updater, install, and release verification paths.

The following are normally treated as trusted local/operator-controlled inputs
unless another bug lets an untrusted actor supply them:

- CLI arguments and text typed directly by the local user.
- The user's own configuration under the Reasonix home directory.
- Explicit `@path` references supplied by the local user to attach local files.
- MCP servers, language servers, hooks, and slash commands installed, enabled,
  or approved by the local user.
- Provider base URLs and model names configured by the local user.

The following can be security issues when reachable by an untrusted actor or
when they bypass the intended boundary:

- Reading or writing files outside the configured workspace without explicit
  local-user intent.
- Following symlinks or path traversal to escape workspace confinement.
- Running shell commands or external tools without the required permission gate.
- Leaking credentials, environment variables, prompt history, local files, or bot
  messages to logs, model providers, MCP servers, crash reports, or telemetry.
- Allowing a website to drive the local HTTP server through CSRF, CORS, or
  content-type bypasses.
- Letting a bot user outside the configured allowlist submit prompts, approve
  tools, or access a project workspace.
- Trusting unverified update artifacts, plugin definitions, or downloaded
  binaries.

## Project Configuration

Files that arrive with a workspace are untrusted input: `reasonix.toml`,
`.reasonix/settings.json`, `.mcp.json` and the project `.env`. Cloning a
repository is not a decision to trust its author, so these files may narrow
what the user configured and never widen it.

| Setting | What a workspace file may do |
| --- | --- |
| `sandbox.bash` | Move `off` to `enforce`, never back |
| `sandbox.network` | Move `true` to `false`, never back |
| `sandbox.forbid_read`, `sandbox.denied_domains` | Add to the user's lists |
| `sandbox.allow_write`, `sandbox.workspace_root` | Apply only when they resolve inside the workspace, symlinks followed; `${VAR}` in any sandbox path expands from the process environment only |
| `sandbox.host_authorities`, a user's `sandbox.allowed_domains` | Nothing |
| `permissions.deny`, `permissions.ask` | Add to the user's rules |
| `permissions.mode`, `permissions.allow`, `permissions.allow_dynamic_bash` | Nothing |
| `desktop.default_tool_approval_mode` | Nothing |
| `[network]` proxy settings | Nothing |
| `[[providers]]`, `tools.system_one` endpoints | Declare them; they stay out of use until approved, and model settings naming them fall back to the user's |

An "always allow" answer, or extra write access, granted in a workspace is
stored under the Reasonix home, not in the workspace.

Programs a workspace names for the host to run stay off until the user
approves them for that workspace:

- Hooks, language server commands, `tools.search.rg_path`,
  `tools.shell.path`, `[browser]` and `tools.system_one.laya.python` are
  approved with `reasonix trust`, or for hooks by saving them from the hooks
  editor.
- An approval is stored under the Reasonix home with a digest of the
  declaration and of the workspace files it names; any change needs approval
  again. Approvals and grants belong to one workspace folder.
- Hooks and language servers are checked against their approval again before
  each start, and refused if a file they name changed, appeared or now
  resolves elsewhere.
- A single program path (`tools.shell.path`, `tools.search.rg_path`,
  `[browser]`, `laya.python`) may not point into the workspace, an
  `allow_write` root, a temporary directory or a toolchain cache the bash jail
  leaves writable, and may not climb with `..`; its approval covers the
  program file's content.
- `tools.system_one.laya.local` is read from the user's configuration only.
- Without an interactive frontend they stay off.
- MCP servers a workspace declares stay off until the user enables them for
  that workspace.

A project value that is not applied is reported as a load warning with the
reason. A way for workspace files to widen any of the above without the
user's approval is a security issue.

## `@` File References

Reasonix supports `@path` references so users can include local files and images
in a prompt. This is intentional local functionality, but implementations must
preserve these invariants:

- In workspace-scoped sessions, relative and absolute paths must resolve under
  the active workspace root before file content is read or attached.
- Path traversal such as `..` must not escape the workspace root.
- Symlinks must not be usable to bypass the intended workspace boundary.
- Unscoped local CLI compatibility must not be exposed to remote, bot, or
  browser-controlled inputs unless an equivalent workspace boundary is applied.
- File content should be size-limited and binary content should not be dumped as
  prompt text.

Static analysis alerts about path expressions should be triaged against these
rules: user-controlled path data is expected, but the access must either stay
inside the configured workspace or be clearly limited to trusted local CLI use.

## Out of Scope

The following reports are usually out of scope unless they demonstrate a bypass
of one of the boundaries above:

- A local user intentionally asks Reasonix to read, edit, or send their own
  files to a configured model provider.
- A local user installs or enables a malicious MCP server, hook, slash command,
  language server, or shell command and then grants it permission.
- A configured model provider, proxy, or MCP server receives data the user
  intentionally sent to it.
- Denial-of-service issues that only affect the local user's own session and do
  not corrupt files, leak secrets, or bypass permissions.
- Issues requiring administrator/root access on the user's machine before
  interacting with Reasonix.
- Vulnerabilities in third-party services, models, proxies, or plugins that are
  not caused by Reasonix behavior.

## Coordinated Disclosure

This fork has no coordinated disclosure process. Any fix lands in the public
history with no advance notice.
