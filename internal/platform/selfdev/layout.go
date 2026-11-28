package selfdev

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

const (
	buildsDirName = "builds"
	currentName   = "current"
	previousName  = "previous"
	stateName     = "state.json"
	manifestName  = "manifest.json"
	exeBaseName   = "reasonix"
)

// Layout is the on-disk root of the self-development store.
type Layout struct{ Root string }

func (l Layout) BuildsDir() string { return filepath.Join(l.Root, buildsDirName) }

func (l Layout) BuildDir(id string) string { return filepath.Join(l.BuildsDir(), id) }

func (l Layout) ExeName() string {
	if runtime.GOOS == "windows" {
		return exeBaseName + ".exe"
	}
	return exeBaseName
}

func (l Layout) Exe(id string) string { return filepath.Join(l.BuildDir(id), l.ExeName()) }

// HostExeName is the Studio kernel of the same build: the process an iteration
// pane talks to, which has to be rebuilt beside the CLI for a switch to reach it.
func (l Layout) HostExeName() string {
	if runtime.GOOS == "windows" {
		return "reasonix-studio-host.exe"
	}
	return "reasonix-studio-host"
}

func (l Layout) HostExe(id string) string {
	return filepath.Join(l.BuildDir(id), l.HostExeName())
}

// Current names the build the supervisor starts.
func (l Layout) Current() (string, error) { return l.readPointer(currentName) }

// Previous names the build a rollback restores.
func (l Layout) Previous() (string, error) { return l.readPointer(previousName) }

func (l Layout) readPointer(name string) (string, error) {
	data, err := os.ReadFile(filepath.Join(l.Root, name))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("selfdev: read %s: %w", name, err)
	}
	return strings.TrimSpace(string(data)), nil
}

func (l Layout) writePointer(name, id string) error {
	if err := os.MkdirAll(l.Root, 0o755); err != nil {
		return fmt.Errorf("selfdev: root: %w", err)
	}
	path := filepath.Join(l.Root, name)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(id+"\n"), 0o644); err != nil {
		return fmt.Errorf("selfdev: write %s: %w", name, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("selfdev: replace %s: %w", name, err)
	}
	return nil
}

// Activate makes id current. remember keeps the outgoing build as the rollback
// target.
func (l Layout) Activate(id string, remember bool) error {
	if id == "" {
		return errors.New("selfdev: empty build id")
	}
	if _, err := os.Stat(l.Exe(id)); err != nil {
		return fmt.Errorf("selfdev: build %q: %w", id, err)
	}
	if remember {
		cur, err := l.Current()
		if err != nil {
			return err
		}
		if cur != "" && cur != id {
			if err := l.writePointer(previousName, cur); err != nil {
				return err
			}
		}
	}
	return l.writePointer(currentName, id)
}

// Rollback restores the build recorded before the last activation.
func (l Layout) Rollback() (string, error) {
	prev, err := l.Previous()
	if err != nil {
		return "", err
	}
	if prev == "" {
		return "", errors.New("selfdev: no previous build")
	}
	if err := l.Activate(prev, false); err != nil {
		return "", err
	}
	return prev, nil
}

// State is what the supervisor last started.
type State struct {
	Build     string `json:"build"`
	PID       int    `json:"pid"`
	StartedAt string `json:"startedAt"`
}

func (l Layout) State() (State, error) {
	var st State
	data, err := os.ReadFile(filepath.Join(l.Root, stateName))
	if errors.Is(err, os.ErrNotExist) {
		return st, nil
	}
	if err != nil {
		return st, fmt.Errorf("selfdev: read state: %w", err)
	}
	if err := json.Unmarshal(data, &st); err != nil {
		return st, fmt.Errorf("selfdev: decode state: %w", err)
	}
	return st, nil
}

func (l Layout) writeState(st State) error {
	if err := os.MkdirAll(l.Root, 0o755); err != nil {
		return err
	}
	data, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(l.Root, stateName), append(data, '\n'), 0o644)
}

// BuildInfo is one build directory's manifest.
type BuildInfo struct {
	ID        string `json:"id"`
	Commit    string `json:"commit"`
	Version   string `json:"version"`
	BuiltAt   string `json:"builtAt"`
	SourceDir string `json:"sourceDir"`
	GoVersion string `json:"goVersion"`
	Size      int64  `json:"size"`
	HostSize  int64  `json:"hostSize,omitempty"`
}

func (l Layout) writeManifest(info BuildInfo) error {
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(l.BuildDir(info.ID), manifestName), append(data, '\n'), 0o644)
}

// Builds lists known builds, newest first.
func (l Layout) Builds() ([]BuildInfo, error) {
	entries, err := os.ReadDir(l.BuildsDir())
	if errors.Is(err, os.ErrNotExist) {
		return []BuildInfo{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("selfdev: list builds: %w", err)
	}
	out := []BuildInfo{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(l.BuildDir(e.Name()), manifestName))
		if err != nil {
			continue
		}
		var info BuildInfo
		if json.Unmarshal(data, &info) != nil {
			continue
		}
		if info.ID == "" {
			info.ID = e.Name()
		}
		out = append(out, info)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].BuiltAt > out[j].BuiltAt })
	return out, nil
}

// Status is what `reasonix self status` renders.
type Status struct {
	Root     string      `json:"root"`
	Current  string      `json:"current"`
	Previous string      `json:"previous"`
	Running  State       `json:"running"`
	Builds   []BuildInfo `json:"builds"`
}

func (l Layout) Status() (Status, error) {
	cur, err := l.Current()
	if err != nil {
		return Status{}, err
	}
	prev, err := l.Previous()
	if err != nil {
		return Status{}, err
	}
	st, err := l.State()
	if err != nil {
		return Status{}, err
	}
	builds, err := l.Builds()
	if err != nil {
		return Status{}, err
	}
	return Status{Root: l.Root, Current: cur, Previous: prev, Running: st, Builds: builds}, nil
}
