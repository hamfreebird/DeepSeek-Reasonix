package selfdev

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

// ResumeEnv marks a kernel that was started because a supervisor restarted it
// rather than because someone opened a workspace. The kernel reads it to give
// the first resumed pane one continuation turn, so a switch does not leave the
// agent waiting to be told to go on.
const ResumeEnv = "REASONIX_SELFDEV_RESUME"

// WorkspaceSupervisorOptions is what one iteration kernel needs to stay up: the
// session it belongs to, and the build that is current each time it starts.
//
// HostPath is the kernel used before a build carries one; once a build does,
// its kernel replaces the fallback, so a switch reaches the pane.
type WorkspaceSupervisorOptions struct {
	ID       string
	Worktree string
	Home     string
	PageDir  string
	HostPath string
	Addr     string
	Version  string
	Env      []string
	Stderr   io.Writer
	Poll     time.Duration
	Health   time.Duration
	// OnStart runs after each successful launch with the token it minted.
	OnStart func(Workspace)
}

// workspaceStartAttempts bounds how many times a kernel that keeps dying before
// its health window is restarted before the supervisor gives up. Each attempt
// rolls back to the previous build when one exists, so a broken switch cannot
// lock the pane out.
const workspaceStartAttempts = 3

// SuperviseWorkspace keeps one iteration kernel running on a fixed address. It
// restarts the kernel when the active build changes — which is what makes a
// pane-triggered switch reach the process that serves it — and after an
// unexpected exit. Each restart carries ResumeEnv so the resumed pane goes on
// with its task instead of only reopening its transcript.
func (l Layout) SuperviseWorkspace(ctx context.Context, opts WorkspaceSupervisorOptions) error {
	if opts.ID == "" || opts.Worktree == "" || opts.PageDir == "" {
		return errors.New("selfdev: workspace id, worktree and page are required")
	}
	poll := opts.Poll
	if poll <= 0 {
		poll = time.Second
	}
	health := opts.Health
	if health <= 0 {
		health = 3 * time.Second
	}
	restarted := false
	failures := 0
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		host, build, err := l.workspaceHost(opts.HostPath)
		if err != nil {
			return err
		}
		env := append([]string{}, opts.Env...)
		if build != "" {
			env = append(env, "REASONIX_SELFDEV_BUILD="+build)
		}
		if restarted {
			env = append(env, ResumeEnv+"=1")
		}
		proc, err := StartWorkspace(ctx, l.Root, WorkspaceOptions{
			ID:       opts.ID,
			Worktree: opts.Worktree,
			Home:     opts.Home,
			HostPath: host,
			PageDir:  opts.PageDir,
			Addr:     opts.Addr,
			Version:  opts.Version,
			Env:      env,
			Stderr:   opts.Stderr,
		})
		if err != nil {
			failures++
			if failures >= workspaceStartAttempts {
				return err
			}
			if !sleepContext(ctx, time.Second) {
				return ctx.Err()
			}
			restarted = true
			continue
		}
		started := time.Now()
		if opts.OnStart != nil {
			opts.OnStart(proc.Workspace)
		}
		changed := make(chan struct{})
		stopWatch := make(chan struct{})
		go watchBuild(l, build, poll, ctx, stopWatch, changed)

		done := make(chan error, 1)
		go func() { done <- proc.Wait() }()
		var runErr error
		select {
		case <-ctx.Done():
			proc.Stop()
			<-done
			close(stopWatch)
			return ctx.Err()
		case <-changed:
			proc.Stop()
			<-done
			close(stopWatch)
			restarted, failures = true, 0
			continue
		case runErr = <-done:
			close(stopWatch)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if time.Since(started) < health {
			failures++
			if failures < workspaceStartAttempts {
				l.rollbackWorkspaceBuild(build)
			}
			if failures >= workspaceStartAttempts {
				if runErr == nil {
					runErr = errors.New("selfdev: the iteration kernel keeps exiting")
				}
				return fmt.Errorf("selfdev: workspace %s: %w", opts.ID, runErr)
			}
		} else {
			failures = 0
		}
		restarted = true
	}
}

// workspaceHost resolves the kernel and the build it came from. A build with a
// kernel wins over the fallback; a fallback names no build, so switching one
// does not restart it.
func (l Layout) workspaceHost(fallback string) (host, build string, err error) {
	id, err := l.Current()
	if err != nil {
		return "", "", err
	}
	if id != "" {
		if _, statErr := os.Stat(l.HostExe(id)); statErr == nil {
			return l.HostExe(id), id, nil
		}
	}
	if fallback == "" {
		return "", "", errors.New("selfdev: no studio host to run; build one with `reasonix self build` or pass --host")
	}
	return fallback, "", nil
}

// rollbackWorkspaceBuild restores the previous build after a kernel that will
// not stay up. The next start reads the pointer, so nothing is returned.
func (l Layout) rollbackWorkspaceBuild(current string) {
	prev, err := l.Previous()
	if err != nil || prev == "" || prev == current {
		return
	}
	if _, err := os.Stat(l.HostExe(prev)); err != nil {
		return
	}
	if err := l.Activate(prev, false); err != nil {
		return
	}
}

func watchBuild(l Layout, want string, poll time.Duration, ctx context.Context, stop <-chan struct{}, changed chan<- struct{}) {
	ticker := time.NewTicker(poll)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			cur, err := l.Current()
			if err == nil && cur != want {
				close(changed)
				return
			}
		}
	}
}

func sleepContext(ctx context.Context, d time.Duration) bool {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
