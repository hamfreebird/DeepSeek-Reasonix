package selfdev

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"reasonix/internal/base/testenv"
)

func initRepo(t *testing.T) string {
	t.Helper()
	dir := testenv.TempDir(t)
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.invalid",
			"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.invalid")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	run("init", "-q")
	run("commit", "-q", "--allow-empty", "-m", "init")
	return dir
}

func TestCreateSessionAddsWorktreeAndPrivateHome(t *testing.T) {
	repo := initRepo(t)
	root := testenv.TempDir(t)
	session, err := CreateSession(root, repo, "dev-one", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(session.Worktree, ".git")); err != nil {
		t.Fatalf("worktree .git: %v", err)
	}
	if _, err := os.Stat(session.Home); err != nil {
		t.Fatalf("home: %v", err)
	}
	if session.Port < 5274 || session.Port > 5473 {
		t.Fatalf("port %d out of range", session.Port)
	}
	if _, err := CreateSession(root, repo, "dev-one", "HEAD"); err == nil {
		t.Fatal("duplicate session id was accepted")
	}
}

func TestListSessionsReadsRecordedOnes(t *testing.T) {
	repo := initRepo(t)
	root := testenv.TempDir(t)
	if _, err := CreateSession(root, repo, "dev-a", "HEAD"); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateSession(root, repo, "dev-b", "HEAD"); err != nil {
		t.Fatal(err)
	}
	sessions, err := ListSessions(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 2 {
		t.Fatalf("sessions = %+v", sessions)
	}
	for _, s := range sessions {
		if !strings.HasPrefix(s.Branch, "selfdev/") || s.Home == "" || s.Worktree == "" {
			t.Fatalf("session shape = %+v", s)
		}
	}
}

func TestSessionPortsStayInRange(t *testing.T) {
	for _, id := range []string{"dev-one", "dev-two", "session-3"} {
		if port := sessionPort(id); port < 5274 || port > 5473 {
			t.Fatalf("%s -> %d out of range", id, port)
		}
	}
}
