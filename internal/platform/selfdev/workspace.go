package selfdev

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// Workspace is a Studio kernel this fork runs on the loopback for one iteration
// session: a fixed address, its own home, and the token a local remote reads.
type Workspace struct {
	ID        string `json:"id"`
	Worktree  string `json:"worktree"`
	Home      string `json:"home"`
	Addr      string `json:"addr"`
	Token     string `json:"token"`
	PID       int    `json:"pid"`
	StartedAt string `json:"startedAt"`
}

// WorkspaceOptions is what starting one needs. HostPath and PageDir come from
// this checkout, not from user configuration.
type WorkspaceOptions struct {
	ID       string
	Worktree string
	Home     string
	HostPath string
	PageDir  string
	Addr     string
	Version  string
	// Env is the host's complete environment (nil inherits the caller's).
	Env []string
	// Stderr receives the kernel's own diagnostics; nil uses this process's.
	Stderr io.Writer
}

type workspaceHandshake struct {
	Version int    `json:"version"`
	Origin  string `json:"origin"`
	Token   string `json:"token"`
}

// WorkspaceProcess is a running host. Holding it holds the stdin lease open,
// which is what keeps the host alive after the start call returns.
type WorkspaceProcess struct {
	Workspace
	cmd   *exec.Cmd
	stdin io.WriteCloser
}

func (p *WorkspaceProcess) Wait() error { return p.cmd.Wait() }

func (p *WorkspaceProcess) Stop() {
	if p.stdin != nil {
		_ = p.stdin.Close()
	}
	if p.cmd.Process != nil {
		_ = p.cmd.Process.Kill()
	}
}

func workspacesDir(root string) string { return filepath.Join(root, "workspaces") }

// WorkspaceTokenPath is the file a local remote entry reads the token from.
func WorkspaceTokenPath(root, id string) string {
	return filepath.Join(workspacesDir(root), id+".token")
}

// StartWorkspace launches the Studio host for one iteration session and records
// the handshake. The returned process keeps running until Wait or Stop.
func StartWorkspace(ctx context.Context, root string, opts WorkspaceOptions) (*WorkspaceProcess, error) {
	if opts.HostPath == "" || opts.PageDir == "" {
		return nil, errors.New("selfdev: host path and page dir are required")
	}
	dir := workspacesDir(root)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("selfdev: workspaces dir: %w", err)
	}
	if err := os.MkdirAll(opts.Home, 0o755); err != nil {
		return nil, fmt.Errorf("selfdev: workspace home: %w", err)
	}
	stdinR, stdinW, err := os.Pipe()
	if err != nil {
		return nil, fmt.Errorf("selfdev: host lease: %w", err)
	}
	cmd := exec.CommandContext(ctx, opts.HostPath,
		"--page", opts.PageDir,
		"--addr", opts.Addr,
		"--studio-version", opts.Version,
	)
	cmd.Dir = opts.Worktree
	// The host shares this process's home: the local remote entry, its token and
	// the sessions the pane opens must resolve against one config.
	cmd.Env = opts.Env
	cmd.Stdin = stdinR
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdinW.Close()
		_ = stdinR.Close()
		return nil, fmt.Errorf("selfdev: host stdout: %w", err)
	}
	cmd.Stderr = opts.Stderr
	if cmd.Stderr == nil {
		cmd.Stderr = os.Stderr
	}
	if err := cmd.Start(); err != nil {
		_ = stdinW.Close()
		_ = stdinR.Close()
		return nil, fmt.Errorf("selfdev: start host: %w", err)
	}
	defer stdinR.Close()

	scanner := bufio.NewScanner(stdout)
	if !scanner.Scan() {
		_ = stdinW.Close()
		return nil, errors.New("selfdev: host closed before its handshake")
	}
	var hs workspaceHandshake
	if err := json.Unmarshal(scanner.Bytes(), &hs); err != nil {
		_ = stdinW.Close()
		return nil, fmt.Errorf("selfdev: host handshake: %w", err)
	}
	go func() { _, _ = io.Copy(io.Discard, stdout) }()
	ws := Workspace{
		ID:        opts.ID,
		Worktree:  opts.Worktree,
		Home:      opts.Home,
		Addr:      opts.Addr,
		Token:     hs.Token,
		PID:       cmd.Process.Pid,
		StartedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := os.WriteFile(WorkspaceTokenPath(root, opts.ID), []byte(hs.Token), 0o600); err != nil {
		_ = stdinW.Close()
		return nil, fmt.Errorf("selfdev: write token: %w", err)
	}
	data, err := json.MarshalIndent(ws, "", "  ")
	if err != nil {
		_ = stdinW.Close()
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, opts.ID+".json"), append(data, '\n'), 0o644); err != nil {
		_ = stdinW.Close()
		return nil, fmt.Errorf("selfdev: write workspace: %w", err)
	}
	return &WorkspaceProcess{Workspace: ws, cmd: cmd, stdin: stdinW}, nil
}
