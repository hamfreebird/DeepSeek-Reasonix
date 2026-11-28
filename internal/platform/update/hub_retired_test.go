package update

import (
	"context"
	"testing"
)

// TestHubStatesTheLocalBuildWithoutAChannel holds the fork's version panel:
// with no published channel there is no fetch, no error, and exactly the row
// for the running build.
func TestHubStatesTheLocalBuildWithoutAChannel(t *testing.T) {
	hub := hubOver(context.Background(), Install{Version: "dev"}, nil)
	if hub.Err != "" {
		t.Fatalf("hub.Err = %q; a fork without a channel must not report a fetch failure", hub.Err)
	}
	if hub.Current != "dev" {
		t.Fatalf("current = %q, want dev", hub.Current)
	}
	if len(hub.Versions) != 1 || hub.Versions[0].Version != "dev" || !hub.Versions[0].Current {
		t.Fatalf("versions = %+v, want one current row", hub.Versions)
	}
}
