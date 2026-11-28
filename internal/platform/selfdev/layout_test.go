package selfdev

import (
	"os"
	"path/filepath"
	"testing"

	"reasonix/internal/base/testenv"
)

func TestActivateAndRollbackTrackPrevious(t *testing.T) {
	layout := Layout{Root: testenv.TempDir(t)}
	for _, id := range []string{"a-20260101T000000", "b-20260101T000100"} {
		if err := os.MkdirAll(layout.BuildDir(id), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(layout.Exe(id), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := layout.Activate("a-20260101T000000", true); err != nil {
		t.Fatal(err)
	}
	if err := layout.Activate("b-20260101T000100", true); err != nil {
		t.Fatal(err)
	}
	cur, _ := layout.Current()
	prev, _ := layout.Previous()
	if cur != "b-20260101T000100" || prev != "a-20260101T000000" {
		t.Fatalf("current/previous = %q/%q", cur, prev)
	}
	restored, err := layout.Rollback()
	if err != nil {
		t.Fatal(err)
	}
	if restored != "a-20260101T000000" {
		t.Fatalf("rollback = %q", restored)
	}
	cur, _ = layout.Current()
	if cur != restored {
		t.Fatalf("current after rollback = %q", cur)
	}
}

func TestActivateRefusesMissingBuild(t *testing.T) {
	layout := Layout{Root: testenv.TempDir(t)}
	if err := layout.Activate("missing", true); err == nil {
		t.Fatal("Activate accepted a build without a binary")
	}
}

func TestBuildsReadManifestsNewestFirst(t *testing.T) {
	layout := Layout{Root: testenv.TempDir(t)}
	for i, info := range []BuildInfo{
		{ID: "old", BuiltAt: "2026-01-01T00:00:00Z"},
		{ID: "new", BuiltAt: "2026-01-02T00:00:00Z"},
		{ID: "ignored"},
	} {
		if err := os.MkdirAll(layout.BuildDir(info.ID), 0o755); err != nil {
			t.Fatal(err)
		}
		if i < 2 {
			if err := layout.writeManifest(info); err != nil {
				t.Fatal(err)
			}
		}
	}
	builds, err := layout.Builds()
	if err != nil {
		t.Fatal(err)
	}
	if len(builds) != 2 || builds[0].ID != "new" || builds[1].ID != "old" {
		t.Fatalf("builds = %+v", builds)
	}
	if builds[0].ID == "" {
		t.Fatal("build without a manifest id was not skipped")
	}
}

func TestStatusReportsPointerAndState(t *testing.T) {
	layout := Layout{Root: testenv.TempDir(t)}
	if err := os.MkdirAll(layout.BuildDir("b1"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(layout.Exe("b1"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := layout.Activate("b1", true); err != nil {
		t.Fatal(err)
	}
	if err := layout.writeState(State{Build: "b1", PID: 42}); err != nil {
		t.Fatal(err)
	}
	status, err := layout.Status()
	if err != nil {
		t.Fatal(err)
	}
	if status.Current != "b1" || status.Running.PID != 42 {
		t.Fatalf("status = %+v", status)
	}
	if status.Root != filepath.Clean(layout.Root) {
		t.Fatalf("root = %q", status.Root)
	}
}
