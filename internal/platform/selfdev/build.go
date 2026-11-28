package selfdev

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// BuildRequest describes one build of the CLI from a source tree. Env is the
// complete environment for the child (nil inherits the caller's); hosts pass it.
type BuildRequest struct {
	SourceDir string
	GoExe     string
	Version   string
	Env       []string
	Stdout    io.Writer
	Stderr    io.Writer
}

// Build compiles ./cmd/reasonix and the Studio kernel beside it into a new
// versioned directory and records the manifest. Both are needed for one switch:
// the CLI is what `self run` supervises, the kernel is what an iteration pane
// talks to, and a pane that kept its old kernel would never see the change. It
// never touches a running binary.
func (l Layout) Build(ctx context.Context, req BuildRequest) (BuildInfo, error) {
	if req.SourceDir == "" {
		return BuildInfo{}, errors.New("selfdev: source dir is required")
	}
	src, err := filepath.Abs(req.SourceDir)
	if err != nil {
		return BuildInfo{}, err
	}
	goexe := req.GoExe
	if goexe == "" {
		goexe = "go"
	}
	commit := gitCommit(ctx, src)
	version := req.Version
	if version == "" {
		version = "dev"
	}
	now := time.Now().UTC()
	id := fmt.Sprintf("%s-%s", commit, now.Format("20060102T150405"))
	dir := l.BuildDir(id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return BuildInfo{}, fmt.Errorf("selfdev: build dir: %w", err)
	}
	exe := l.Exe(id)
	ldflags := fmt.Sprintf("-s -w -X main.version=%s -X main.gitCommit=%s -X main.buildTimeUTC=%s",
		version, commit, now.Format("2006-01-02T15:04:05Z"))
	cmd := exec.CommandContext(ctx, goexe, "build", "-trimpath", "-ldflags", ldflags, "-o", exe, "./cmd/reasonix")
	cmd.Dir = src
	cmd.Env = req.Env
	cmd.Stdout = req.Stdout
	cmd.Stderr = req.Stderr
	if err := cmd.Run(); err != nil {
		_ = os.RemoveAll(dir)
		return BuildInfo{}, fmt.Errorf("selfdev: go build: %w", err)
	}
	fi, err := os.Stat(exe)
	if err != nil {
		_ = os.RemoveAll(dir)
		return BuildInfo{}, fmt.Errorf("selfdev: built binary: %w", err)
	}
	hostExe := l.HostExe(id)
	host := exec.CommandContext(ctx, goexe, "build", "-trimpath",
		"-ldflags", "-s -w -X main.version="+version, "-o", hostExe, "./cmd/reasonix-studio-host")
	host.Dir = src
	host.Env = req.Env
	host.Stdout = req.Stdout
	host.Stderr = req.Stderr
	if err := host.Run(); err != nil {
		_ = os.RemoveAll(dir)
		return BuildInfo{}, fmt.Errorf("selfdev: go build studio host: %w", err)
	}
	hfi, err := os.Stat(hostExe)
	if err != nil {
		_ = os.RemoveAll(dir)
		return BuildInfo{}, fmt.Errorf("selfdev: built studio host: %w", err)
	}
	info := BuildInfo{
		ID:        id,
		Commit:    commit,
		Version:   version,
		BuiltAt:   now.Format(time.RFC3339),
		SourceDir: src,
		GoVersion: goVersion(ctx, goexe),
		Size:      fi.Size(),
		HostSize:  hfi.Size(),
	}
	if err := l.writeManifest(info); err != nil {
		return BuildInfo{}, err
	}
	return info, nil
}

func gitCommit(ctx context.Context, dir string) string {
	out, err := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "--short=12", "HEAD").Output()
	if err != nil {
		return "nogit"
	}
	return strings.TrimSpace(string(out))
}

func goVersion(ctx context.Context, goexe string) string {
	out, err := exec.CommandContext(ctx, goexe, "version").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
