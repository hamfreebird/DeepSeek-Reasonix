package attach

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"

	"reasonix/internal/base/testenv"
	"reasonix/internal/contract/config"
	"reasonix/internal/platform/remote"
	"reasonix/internal/platform/remote/bootstrap"
)

// localBook records one loopback kernel in a private home, the way
// `reasonix self workspace start` does.
func localBook(t *testing.T, workspace, token string) {
	t.Helper()
	cfg := config.LoadForEdit(config.UserConfigPath())
	if err := cfg.UpsertRemoteHost(config.RemoteHostEntry{
		Name:      "selfdev-iter1",
		Kind:      config.RemoteKindLocal,
		Host:      "127.0.0.1",
		Port:      5290,
		Workspace: workspace,
		TokenFile: token,
	}); err != nil {
		t.Fatal(err)
	}
	if err := cfg.SaveTo(config.UserConfigPath()); err != nil {
		t.Fatal(err)
	}
}

// TestLocalKernelAnswersWithoutDialing holds the whole local-attach path to the
// one thing it must never do: ask SSH for a kernel this machine already runs.
// Probe, Browse and Attach all reach the same book row, and a connection here
// is the failure the user sees as "host is not reached over ssh".
func TestLocalKernelAnswersWithoutDialing(t *testing.T) {
	home := testenv.TempDir(t)
	t.Setenv("REASONIX_HOME", home)
	workspace := testenv.TempDir(t)
	for _, dir := range []string{"alpha", "beta"} {
		if err := os.MkdirAll(filepath.Join(workspace, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(workspace, "file.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	token := filepath.Join(home, "iter1.token")
	if err := os.WriteFile(token, []byte("secret"), 0o600); err != nil {
		t.Fatal(err)
	}
	localBook(t, workspace, token)

	var dials atomic.Int32
	pool := NewPool(context.Background(), Options{Dial: func(string, Prompts) (*remote.Client, error) {
		dials.Add(1)
		return nil, errors.New("must not dial a local kernel")
	}})

	report, err := pool.Probe(context.Background(), "selfdev-iter1")
	if err != nil {
		t.Fatalf("Probe: %v", err)
	}
	if !report.Ready() || report.OS != runtime.GOOS {
		t.Fatalf("Probe = %+v, want this machine and at least one open route", report)
	}
	if !slices.ContainsFunc(report.Routes, func(r bootstrap.Route) bool { return r.Name == "local" && r.OK() }) {
		t.Fatalf("Probe routes = %+v, want the local route open", report.Routes)
	}

	listing, err := pool.Browse(context.Background(), "selfdev-iter1", workspace)
	if err != nil {
		t.Fatalf("Browse: %v", err)
	}
	names := make([]string, 0, len(listing.Folders))
	for _, f := range listing.Folders {
		names = append(names, f.Name)
	}
	if !slices.Contains(names, "alpha") || !slices.Contains(names, "beta") {
		t.Fatalf("Browse folders = %v, want alpha and beta", names)
	}
	if slices.Contains(names, "file.txt") {
		t.Fatalf("Browse listed a file: %v", names)
	}

	ep, err := pool.Attach(context.Background(), "local:selfdev-iter1", "", Call{})
	if err != nil {
		t.Fatalf("Attach: %v", err)
	}
	ep.Release()
	if ep.Addr != net.JoinHostPort("127.0.0.1", "5290") || ep.Token != "secret" {
		t.Fatalf("Attach = %+v, want the entry's address and token file", ep)
	}

	if n := dials.Load(); n != 0 {
		t.Fatalf("dialed %d time(s), want none for a local kernel", n)
	}
}
