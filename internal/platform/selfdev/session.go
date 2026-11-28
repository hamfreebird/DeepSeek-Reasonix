package selfdev

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	worktreesDirName = "worktrees"
	sessionsDirName  = "sessions"
	sessionName      = "session.json"
)

// Session is one isolated development worktree with its own home and builds.
type Session struct {
	ID        string `json:"id"`
	Repo      string `json:"repo"`
	Worktree  string `json:"worktree"`
	Branch    string `json:"branch"`
	Home      string `json:"home"`
	Root      string `json:"root"`
	Port      int    `json:"port"`
	CreatedAt string `json:"createdAt"`
}

func (s Session) Layout() Layout { return Layout{Root: s.Root} }

// CreateSession adds a git worktree, a private reasonix home and a build store
// for id. Nothing outside root and the worktree is written.
func CreateSession(root, repo, id, base string) (Session, error) {
	if id == "" {
		return Session{}, errors.New("selfdev: session id is required")
	}
	if base == "" {
		base = "HEAD"
	}
	repo, err := filepath.Abs(repo)
	if err != nil {
		return Session{}, err
	}
	worktree := filepath.Join(root, worktreesDirName, id)
	branch := "selfdev/" + id
	if _, err := os.Stat(worktree); err == nil {
		return Session{}, fmt.Errorf("selfdev: worktree %s already exists", worktree)
	}
	if err := os.MkdirAll(filepath.Dir(worktree), 0o755); err != nil {
		return Session{}, fmt.Errorf("selfdev: worktrees dir: %w", err)
	}
	cmd := exec.Command("git", "-C", repo, "worktree", "add", "-b", branch, worktree, base)
	if out, err := cmd.CombinedOutput(); err != nil {
		return Session{}, fmt.Errorf("selfdev: worktree add: %w: %s", err, strings.TrimSpace(string(out)))
	}
	s := Session{
		ID:        id,
		Repo:      repo,
		Worktree:  worktree,
		Branch:    branch,
		Home:      filepath.Join(root, sessionsDirName, id, "home"),
		Root:      filepath.Join(root, sessionsDirName, id),
		Port:      sessionPort(id),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := os.MkdirAll(s.Home, 0o755); err != nil {
		return Session{}, fmt.Errorf("selfdev: session home: %w", err)
	}
	if err := s.save(); err != nil {
		return Session{}, err
	}
	return s, nil
}

func (s Session) save() error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(s.Root, sessionName), append(data, '\n'), 0o644)
}

// ListSessions reads the sessions recorded under root, newest first.
func ListSessions(root string) ([]Session, error) {
	entries, err := os.ReadDir(filepath.Join(root, sessionsDirName))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("selfdev: list sessions: %w", err)
	}
	var out []Session
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, sessionsDirName, e.Name(), sessionName))
		if err != nil {
			continue
		}
		var s Session
		if json.Unmarshal(data, &s) != nil {
			continue
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt > out[j].CreatedAt })
	return out, nil
}

// sessionPort gives each session a stable port in a private range.
func sessionPort(id string) int {
	sum := 0
	for _, r := range id {
		sum = (sum*31 + int(r)) % 200
	}
	return 5274 + sum
}
