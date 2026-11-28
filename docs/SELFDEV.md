---
owner: @hamfreebird
backup: @github-handle
status: active
reviewed: 2026-11-29
---

# Self-development loop

## Purpose

Let the agent change Reasonix's own CLI source, build it, and reload a running
supervisor without disturbing other sessions or projects.

Go cannot replace running code, so the loop is: build into a versioned
directory, point `current` at it, and let a thin supervisor restart the child
process. The frontend reloads separately (Vite HMR in development, a window
reload after a build otherwise).

## Commands

| Command | What it does |
| --- | --- |
| `reasonix self build [--dir DIR]` | Build `./cmd/reasonix` into `<home>/selfdev/builds/<commit>-<ts>` |
| `reasonix self list` | Known builds, newest first |
| `reasonix self switch <id\|latest>` | Make the build the supervisor's next start; records the outgoing one |
| `reasonix self rollback` | Restore the outgoing build |
| `reasonix self status [--json]` | Pointer, running process and builds |
| `reasonix self run -- <args>` | Run the active build under the supervisor |
| `reasonix dev [--base REF] [--id NAME] -- <args>` | Create an isolated worktree session and run it under the supervisor |

`reasonix dev` creates `git worktree` at `<home>/selfdev/worktrees/<id>` on
branch `selfdev/<id>`, a private `REASONIX_HOME` at `<home>/selfdev/sessions/<id>/home`,
its own build store and a port in `5274-5473` (`REASONIX_SELFDEV_PORT`).

## Steps

1. Start the supervisor once: `reasonix self run`.
2. Build a change: `reasonix self build`.
3. Activate it: `reasonix self switch latest`. The supervisor kills the child
   and starts the new build within one second, with `-c` so the interrupted
   session resumes.
4. If the new build exits during the 3-second health window, the supervisor
   restores `previous` and restarts once.

## Isolation

Each `dev` session owns a worktree, a reasonix home, a build store and a port,
so parallel projects are unaffected. Never write to another project's checkout;
verify it read-only (`git status`, `go list -deps`, summaries).

## Cache

Restarting the supervisor does not change the system-prompt prefix, so the
provider prefix cache stays warm. A change to tool schemas or prompt text is a
one-time expected miss, not a regression: `internal/assembly/boot` effect tests
hold the prefix stable.

## Recovery

Builds are never deleted automatically. A bad build can be left alone; switch
back to the id shown by `reasonix self status`. The worktree and its branch stay
until removed with `git worktree remove` and `git branch -D`.

## The iteration workspace

`reasonix self workspace start` runs a Studio kernel for one iteration on the
loopback and records it as a local remote in the host book:

```sh
reasonix self workspace start --id iter1 --port 5290
```

It prints the host name (`selfdev-iter1`). Open it from Studio's remote hosts:
the pane is a normal conversation over the checkout, and the `reasonix self
build` / `switch` it runs are the ones the supervisor reloads next. The host
shares this process's home, so settings, sessions and the token resolve once.

## Starting the next iteration

1. Build the current tree once with `make build` (or `reasonix self build`).
2. Start an isolated session with `reasonix dev --base HEAD`. It prints the
   worktree, private home and port, then supervises its own build.
3. Edit inside that worktree. `reasonix self build && reasonix self switch latest`
   reloads the supervisor without touching other sessions.
4. Verify a parallel project read-only before trusting the change: `git -C <other>
   status`, `go list -deps`, never a write.
5. Land the change as a normal commit on `studio`; the worktree and branch
   remain until `git worktree remove` and `git branch -D`.
