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

const resumeHelperSource = `package main

import (
	"os"
	"strings"
	"time"
)

func main() {
	f, _ := os.OpenFile(os.Getenv("SELFDEV_ARGV"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if f != nil {
		_, _ = f.WriteString(strings.Join(os.Args[1:], " ") + "\n")
		_ = f.Close()
	}
	time.Sleep(1200 * time.Millisecond)
}
`

// TestSuperviseRestartsWithContinue proves the loop, not just the argument
// helper: a switch kills the child and the replacement is started with -c.
func TestSuperviseRestartsWithContinue(t *testing.T) {
	root := testenv.TempDir(t)
	src := filepath.Join(root, "helper.go")
	if err := os.WriteFile(src, []byte(resumeHelperSource), 0o644); err != nil {
		t.Fatal(err)
	}
	layout := Layout{Root: root}
	for _, id := range []string{"a", "b"} {
		if err := os.MkdirAll(layout.BuildDir(id), 0o755); err != nil {
			t.Fatal(err)
		}
		build := exec.Command("go", "build", "-o", layout.Exe(id), src)
		build.Env = os.Environ()
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build helper: %v: %s", err, out)
		}
	}
	argvFile := filepath.Join(root, "argv.txt")
	if err := layout.Activate("a", true); err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(500 * time.Millisecond)
		_ = layout.Activate("b", true)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err := layout.Supervise(ctx, SupervisorOptions{
		Env:    append(os.Environ(), "SELFDEV_ARGV="+argvFile),
		Resume: true,
		Poll:   50 * time.Millisecond,
		Health: 200 * time.Millisecond,
		Stdout: io.Discard,
		Stderr: io.Discard,
	})
	if err != nil && ctx.Err() == nil {
		t.Fatalf("Supervise: %v", err)
	}
	data, err := os.ReadFile(argvFile)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) < 2 {
		t.Fatalf("helper started %d time(s), want 2: %q", len(lines), string(data))
	}
	if lines[0] != "" {
		t.Fatalf("first start args = %q, want none", lines[0])
	}
	if lines[1] != "-c" {
		t.Fatalf("restart args = %q, want -c", lines[1])
	}
}
