package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"reasonix/internal/contract/config"
	"reasonix/internal/platform/selfdev"
)

// selfCommand owns `reasonix self`: build, switch, roll back and supervise
// builds produced from this source tree.
func selfCommand(args []string, version string) int {
	layout := selfdev.Layout{Root: filepath.Join(config.ReasonixHomeDir(), "selfdev")}
	if len(args) == 0 {
		selfUsage()
		return 2
	}
	sub, rest := args[0], args[1:]
	pos, jsonOut, dir := selfArgs(rest)
	switch sub {
	case "status":
		status, err := layout.Status()
		if err != nil {
			return selfFail(err)
		}
		if jsonOut {
			return selfJSON(status)
		}
		fmt.Printf("root:     %s\n", status.Root)
		fmt.Printf("current:  %s\n", selfOrDash(status.Current))
		fmt.Printf("previous: %s\n", selfOrDash(status.Previous))
		if status.Running.Build != "" {
			fmt.Printf("running:  %s (pid %d, since %s)\n", status.Running.Build, status.Running.PID, status.Running.StartedAt)
		}
		fmt.Println("builds:")
		for _, b := range status.Builds {
			mark := " "
			if b.ID == status.Current {
				mark = "*"
			}
			fmt.Printf(" %s %-32s %-14s %s\n", mark, b.ID, b.Commit, b.BuiltAt)
		}
		return 0
	case "list":
		builds, err := layout.Builds()
		if err != nil {
			return selfFail(err)
		}
		if jsonOut {
			return selfJSON(builds)
		}
		for _, b := range builds {
			fmt.Printf("%s\t%s\t%s\n", b.ID, b.Commit, b.BuiltAt)
		}
		return 0
	case "build":
		source := dir
		if source == "" {
			source = "."
		}
		info, err := layout.Build(context.Background(), selfdev.BuildRequest{
			SourceDir: source,
			Version:   version,
			Env:       append(os.Environ(), "CGO_ENABLED=0"),
			Stdout:    os.Stderr,
			Stderr:    os.Stderr,
		})
		if err != nil {
			return selfFail(err)
		}
		if jsonOut {
			return selfJSON(info)
		}
		fmt.Printf("built %s (%s, %d bytes)\n", info.ID, info.Commit, info.Size)
		fmt.Printf("activate it with: reasonix self switch %s\n", info.ID)
		return 0
	case "switch":
		if len(pos) == 0 {
			selfUsage()
			return 2
		}
		id := pos[0]
		if id == "latest" {
			builds, err := layout.Builds()
			if err != nil || len(builds) == 0 {
				return selfFail(errors.New("no builds to switch to"))
			}
			id = builds[0].ID
		}
		if err := layout.Activate(id, true); err != nil {
			return selfFail(err)
		}
		fmt.Printf("active build: %s\n", id)
		return 0
	case "rollback":
		id, err := layout.Rollback()
		if err != nil {
			return selfFail(err)
		}
		fmt.Printf("rolled back to: %s\n", id)
		return 0
	case "workspace":
		return selfWorkspaceCommand(layout, rest, version)
	case "run":
		return selfRun(layout, pos)
	default:
		selfUsage()
		return 2
	}
}

// SelfDevMain dispatches the self-development commands before the CLI's own
// argument parsing, keeping them out of the CLI file's size budget.
func SelfDevMain(cmd string, args []string, version string) int {
	if cmd == "dev" {
		return devCommand(args, version)
	}
	return selfCommand(args, version)
}

func selfRun(layout selfdev.Layout, args []string) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := layout.Supervise(ctx, selfdev.SupervisorOptions{Args: args, Env: os.Environ(), Resume: true}); err != nil {
		if errors.Is(err, context.Canceled) {
			return 130
		}
		return selfFail(err)
	}
	return 0
}

func selfArgs(args []string) (pos []string, jsonOut bool, dir string) {
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--json":
			jsonOut = true
		case args[i] == "--dir" && i+1 < len(args):
			i++
			dir = args[i]
		case strings.HasPrefix(args[i], "--dir="):
			dir = strings.TrimPrefix(args[i], "--dir=")
		default:
			pos = append(pos, args[i])
		}
	}
	return pos, jsonOut, dir
}

func selfJSON(v any) int {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return selfFail(err)
	}
	fmt.Println(string(data))
	return 0
}

func selfFail(err error) int {
	fmt.Fprintln(os.Stderr, "reasonix self:", err)
	return 1
}

func selfOrDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func selfUsage() {
	fmt.Fprint(os.Stderr, `usage: reasonix self <command>

  status [--json]                 active build, rollback target, running process
  list [--json]                   known builds, newest first
  build [--dir DIR] [--json]      build ./cmd/reasonix into a versioned directory
  switch <id|latest>              make a build the supervisor's next start
  rollback                        restore the build replaced by the last switch
  run [-- args...]                supervise the active build and restart on switch

Builds live under <reasonix home>/selfdev/builds; nothing replaces a running
binary. Start `+"`reasonix self run`"+` once, then `+"`reasonix self switch`"+` from
another terminal to reload the CLI without losing the supervisor.
`)
}
