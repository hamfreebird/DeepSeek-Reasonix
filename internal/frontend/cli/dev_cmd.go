package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"reasonix/internal/contract/config"
	"reasonix/internal/platform/selfdev"
)

// devCommand starts an isolated self-development session: its own git worktree,
// reasonix home, build store and port, so parallel projects stay untouched.
func devCommand(args []string, version string) int {
	base, id := "HEAD", ""
	var childArgs []string
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--base" && i+1 < len(args):
			i++
			base = args[i]
		case strings.HasPrefix(args[i], "--base="):
			base = strings.TrimPrefix(args[i], "--base=")
		case args[i] == "--id" && i+1 < len(args):
			i++
			id = args[i]
		case strings.HasPrefix(args[i], "--id="):
			id = strings.TrimPrefix(args[i], "--id=")
		case args[i] == "--":
			childArgs = append(childArgs, args[i+1:]...)
			i = len(args)
		default:
			childArgs = append(childArgs, args[i])
		}
	}
	if id == "" {
		id = "dev-" + time.Now().UTC().Format("20060102T150405")
	}
	repo, err := selfRepoRoot()
	if err != nil {
		return selfFail(err)
	}
	root := filepath.Join(config.ReasonixHomeDir(), "selfdev")
	session, err := selfdev.CreateSession(root, repo, id, base)
	if err != nil {
		return selfFail(err)
	}
	fmt.Printf("session:  %s\nworktree: %s\nbranch:   %s\nhome:     %s\nport:     %d\n",
		session.ID, session.Worktree, session.Branch, session.Home, session.Port)
	layout := session.Layout()
	info, err := layout.Build(context.Background(), selfdev.BuildRequest{
		SourceDir: session.Worktree,
		Version:   version,
		Env:       append(os.Environ(), "CGO_ENABLED=0"),
		Stdout:    os.Stderr,
		Stderr:    os.Stderr,
	})
	if err != nil {
		return selfFail(err)
	}
	if err := layout.Activate(info.ID, true); err != nil {
		return selfFail(err)
	}
	fmt.Printf("build:    %s\n", info.ID)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	env := []string{
		"REASONIX_HOME=" + session.Home,
		"REASONIX_SELFDEV_SESSION=" + session.ID,
		"REASONIX_SELFDEV_PORT=" + strconv.Itoa(session.Port),
	}
	if err := layout.Supervise(ctx, selfdev.SupervisorOptions{
		Args:   childArgs,
		Env:    append(os.Environ(), env...),
		Dir:    session.Worktree,
		Resume: true,
	}); err != nil {
		if errors.Is(err, context.Canceled) {
			return 130
		}
		return selfFail(err)
	}
	return 0
}

func selfRepoRoot() (string, error) {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", fmt.Errorf("selfdev: a git repository is required: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}
