package boot

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"reasonix/internal/contract/event"
	"reasonix/internal/contract/provider"
	"reasonix/internal/platform/selfdev"
)

// TestEffectSelfDevSwitchKeepsProviderPrefix holds the promise a hot switch
// makes: moving the active build changes no byte the provider sees. One
// workspace and one config are built three times, with a real selfdev switch
// between them, and the provider boundary is compared.
func TestEffectSelfDevSwitchKeepsProviderPrefix(t *testing.T) {
	isolateConfigHome(t)
	dir := robustTempDir(t)
	t.Chdir(dir)
	layout := selfdev.Layout{Root: filepath.Join(dir, "selfdev")}
	for _, id := range []string{"a-20260101T000000", "b-20260101T000001"} {
		if err := os.MkdirAll(layout.BuildDir(id), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(layout.Exe(id), []byte("binary"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	measure := func(kind string) string {
		t.Helper()
		writeFile(t, dir, "reasonix.toml", `
default_model = "test-model"

[agent]
system_prompt = "BASE"

[[providers]]
name = "test-model"
kind = "`+kind+`"
model = "x"
`)
		approveWorkspace(t, dir)
		rec := &effectRecordingProvider{}
		provider.Register(kind, func(provider.Config) (provider.Provider, error) { return rec, nil })
		ctrl, err := Build(context.Background(), Options{Sink: event.Discard})
		if err != nil {
			t.Fatalf("Build: %v", err)
		}
		defer ctrl.Close()
		if err := ctrl.Run(context.Background(), "reply ok"); err != nil {
			t.Fatalf("Run: %v", err)
		}
		reqs := rec.requests()
		if len(reqs) == 0 {
			t.Fatal("no provider request was recorded")
		}
		body, err := json.Marshal(struct {
			Messages []provider.Message
			Tools    []provider.ToolSchema
		}{reqs[0].Messages, reqs[0].Tools})
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}

	before := measure("selfdev-prefix-before")
	if err := layout.Activate("a-20260101T000000", true); err != nil {
		t.Fatal(err)
	}
	afterA := measure("selfdev-prefix-a")
	if err := layout.Activate("b-20260101T000001", true); err != nil {
		t.Fatal(err)
	}
	afterB := measure("selfdev-prefix-b")

	if afterA != before || afterB != before {
		t.Fatalf("a selfdev switch moved the provider-visible prefix\nbefore=%s\nafter-a=%s\nafter-b=%s", before, afterA, afterB)
	}
}
