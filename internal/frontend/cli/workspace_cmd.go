package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"reasonix/internal/contract/config"
	"reasonix/internal/platform/selfdev"
)

// selfWorkspaceCommand starts a Studio kernel on the loopback for one iteration
// session and records it as a local remote host, so a pane can open it. The
// entry is written before the host starts: the host reads configuration once.
func selfWorkspaceCommand(layout selfdev.Layout, args []string, version string) int {
	_, jsonOut, _ := selfArgs(args)
	id, worktree, page, hostPath, home := "", "", "", "", ""
	port := 5280
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--id" && i+1 < len(args):
			i++
			id = args[i]
		case strings.HasPrefix(args[i], "--id="):
			id = strings.TrimPrefix(args[i], "--id=")
		case args[i] == "--worktree" && i+1 < len(args):
			i++
			worktree = args[i]
		case args[i] == "--page" && i+1 < len(args):
			i++
			page = args[i]
		case args[i] == "--host" && i+1 < len(args):
			i++
			hostPath = args[i]
		case args[i] == "--home" && i+1 < len(args):
			i++
			home = args[i]
		case args[i] == "--port" && i+1 < len(args):
			i++
			if n, err := strconv.Atoi(args[i]); err == nil {
				port = n
			}
		}
	}
	if id == "" {
		id = "workspace-" + time.Now().UTC().Format("20060102T150405")
	}
	cwd, err := os.Getwd()
	if err != nil {
		return selfFail(err)
	}
	if worktree == "" {
		worktree = cwd
	}
	if page == "" {
		page = filepath.Join(worktree, "desktop", "frontend-next", "dist")
	}
	if hostPath == "" {
		hostPath = filepath.Join(worktree, "desktop", "electron", "bin", "reasonix-studio-host.exe")
	}
	if home == "" {
		home = filepath.Join(layout.Root, "workspaces", id, "home")
	}
	name := "selfdev-" + id
	cfg := config.LoadForEdit(config.UserConfigPath())
	if err := cfg.UpsertRemoteHost(config.RemoteHostEntry{
		Name:      name,
		Kind:      config.RemoteKindLocal,
		Host:      "127.0.0.1",
		Port:      port,
		Workspace: worktree,
		TokenFile: selfdev.WorkspaceTokenPath(layout.Root, id),
	}); err != nil {
		return selfFail(err)
	}
	if err := cfg.SaveTo(config.UserConfigPath()); err != nil {
		return selfFail(err)
	}
	if jsonOut {
		ws, err := selfdev.StartWorkspace(context.Background(), layout.Root, selfdev.WorkspaceOptions{
			ID:       id,
			Worktree: worktree,
			Home:     home,
			HostPath: hostPath,
			PageDir:  page,
			Addr:     "127.0.0.1:" + strconv.Itoa(port),
			Version:  version,
			Env:      os.Environ(),
			Stderr:   os.Stderr,
		})
		if err != nil {
			return selfFail(err)
		}
		return selfJSON(ws.Workspace)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	said := false
	err = layout.SuperviseWorkspace(ctx, selfdev.WorkspaceSupervisorOptions{
		ID:       id,
		Worktree: worktree,
		Home:     home,
		HostPath: hostPath,
		PageDir:  page,
		Addr:     "127.0.0.1:" + strconv.Itoa(port),
		Version:  version,
		Env:      os.Environ(),
		Stderr:   os.Stderr,
		OnStart: func(ws selfdev.Workspace) {
			if said {
				return
			}
			said = true
			fmt.Printf("workspace: %s\nhost:      %s\naddr:      %s\npid:       %d\n", id, name, ws.Addr, ws.PID)
			fmt.Printf("open it from Studio's remote hosts; a switch or a crash restarts the kernel here\n")
		},
	})
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return 130
		}
		return selfFail(err)
	}
	return 0
}
