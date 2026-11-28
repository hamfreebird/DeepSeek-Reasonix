package selfdev

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

// SupervisorOptions configures one supervisor loop.
type SupervisorOptions struct {
	Args   []string
	Env    []string
	Dir    string
	Resume bool
	Poll   time.Duration
	Health time.Duration
	Stdout io.Writer
	Stderr io.Writer
}

// Supervise runs the current build and restarts it when the pointer changes. A
// build that dies during the health window rolls back once, so a broken build
// cannot lock the loop out.
func (l Layout) Supervise(ctx context.Context, opts SupervisorOptions) error {
	poll := opts.Poll
	if poll <= 0 {
		poll = time.Second
	}
	health := opts.Health
	if health <= 0 {
		health = 3 * time.Second
	}
	stdout, stderr := opts.Stdout, opts.Stderr
	if stdout == nil {
		stdout = os.Stdout
	}
	if stderr == nil {
		stderr = os.Stderr
	}
	rollbacks := 0
	restarted := false
	for {
		id, err := l.Current()
		if err != nil {
			return err
		}
		if id == "" {
			return errors.New("selfdev: no active build; run `reasonix self build` and `reasonix self switch <id>`")
		}
		child := exec.Command(l.Exe(id), restartArgs(opts.Args, opts.Resume, restarted)...)
		child.Dir = opts.Dir
		child.Stdin = os.Stdin
		child.Stdout = stdout
		child.Stderr = stderr
		childEnv := append([]string{}, opts.Env...)
		childEnv = append(childEnv, "REASONIX_SELFDEV_BUILD="+id, "REASONIX_SELFDEV_ROOT="+l.Root)
		child.Env = childEnv
		started := time.Now()
		if err := child.Start(); err != nil {
			return fmt.Errorf("selfdev: start %s: %w", id, err)
		}
		_ = l.writeState(State{Build: id, PID: child.Process.Pid, StartedAt: started.UTC().Format(time.RFC3339)})

		changed := make(chan struct{})
		stop := make(chan struct{})
		go func() {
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
					if err == nil && cur != "" && cur != id {
						close(changed)
						return
					}
				}
			}
		}()

		done := make(chan error, 1)
		go func() { done <- child.Wait() }()
		var runErr error
		select {
		case <-ctx.Done():
			_ = child.Process.Kill()
			<-done
			close(stop)
			return ctx.Err()
		case <-changed:
			_ = child.Process.Kill()
			<-done
			close(stop)
			restarted = true
			continue
		case runErr = <-done:
			close(stop)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if time.Since(started) < health && rollbacks < 2 {
			if prev, err := l.Previous(); err == nil && prev != "" && prev != id {
				if err := l.Activate(prev, false); err == nil {
					rollbacks++
					restarted = true
					continue
				}
			}
		}
		if runErr == nil {
			return nil
		}
		return runErr
	}
}

// restartArgs adds --continue on a restart so the new process picks up the
// session the supervisor interrupted. A one-off run keeps its arguments.
func restartArgs(args []string, resume, restarted bool) []string {
	if !restarted || !resume || len(args) > 0 {
		return args
	}
	return []string{"-c"}
}
