package selfdev

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"reasonix/internal/base/testenv"
)

const workspaceHelperSource = `package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	f, _ := os.OpenFile(os.Getenv("SELFDEV_STARTS"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if f != nil {
		fmt.Fprintf(f, "build=%s resume=%s\n", os.Getenv("REASONIX_SELFDEV_BUILD"), os.Getenv("REASONIX_SELFDEV_RESUME"))
		_ = f.Close()
	}
	fmt.Println("{\"version\":1,\"origin\":\"http://127.0.0.1:1\",\"token\":\"fixture-token\"}")
	time.Sleep(10 * time.Second)
}
`

// TestSuperviseWorkspaceRestartsWithResume proves the loop, not the launch: a
// switched build restarts the kernel, the replacement is the new build's, and
// the restart carries the marker the kernel continues a pane on.
func TestSuperviseWorkspaceRestartsWithResume(t *testing.T) {
	root := testenv.TempDir(t)
	src := filepath.Join(root, "helper.go")
	if err := os.WriteFile(src, []byte(workspaceHelperSource), 0o644); err != nil {
		t.Fatal(err)
	}
	layout := Layout{Root: root}
	for _, id := range []string{"a", "b"} {
		if err := os.MkdirAll(layout.BuildDir(id), 0o755); err != nil {
			t.Fatal(err)
		}
		// Activate checks the CLI beside the kernel; the supervisor runs the
		// kernel, so only that one has to be executable.
		if err := os.WriteFile(layout.Exe(id), []byte("cli"), 0o755); err != nil {
			t.Fatal(err)
		}
		build := exec.Command("go", "build", "-o", layout.HostExe(id), src)
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build helper: %v: %s", err, out)
		}
	}
	starts := filepath.Join(root, "starts.txt")
	if err := layout.Activate("a", true); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- layout.SuperviseWorkspace(ctx, WorkspaceSupervisorOptions{
			ID:       "iter",
			Worktree: root,
			Home:     filepath.Join(root, "home"),
			PageDir:  root,
			Addr:     "127.0.0.1:0",
			Env:      append(os.Environ(), "SELFDEV_STARTS="+starts),
			Poll:     20 * time.Millisecond,
			Health:   time.Second,
			Stderr:   io.Discard,
		})
	}()

	lines := waitStarts(t, starts, 1)
	if !strings.Contains(lines[0], "build=a") || strings.Contains(lines[0], "resume=1") {
		t.Fatalf("first start = %q, want build a with no resume marker", lines[0])
	}
	if err := layout.Activate("b", true); err != nil {
		t.Fatal(err)
	}
	lines = waitStarts(t, starts, 2)
	if !strings.Contains(lines[1], "build=b") {
		t.Fatalf("second start = %q, want build b", lines[1])
	}
	if !strings.Contains(lines[1], "resume=1") {
		t.Fatalf("second start = %q, want the resume marker", lines[1])
	}
	cancel()
	if err := <-done; err != nil && ctx.Err() == nil {
		t.Fatalf("SuperviseWorkspace: %v", err)
	}
}

// waitStarts reads the helper's start log until it has want lines.
func waitStarts(t *testing.T, path string, want int) []string {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		data, err := os.ReadFile(path)
		if err == nil {
			lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
			if len(lines) >= want {
				return lines
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	data, _ := os.ReadFile(path)
	t.Fatalf("helper started %d time(s), want %d: %q", strings.Count(string(data), "\n"), want, string(data))
	return nil
}
