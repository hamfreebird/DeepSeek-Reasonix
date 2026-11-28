package serve

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"reasonix/internal/base/testenv"
)

// The pane's own controls reach the machine the conversation runs on, not this
// window's build store.
func TestIterationPaneDrivesTheFarBuildStore(t *testing.T) {
	t.Setenv("REASONIX_HOME", testenv.TempDir(t))
	var mu sync.Mutex
	var seen []string
	far := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		seen = append(seen, r.Method+" "+r.URL.Path+" "+strings.TrimSpace(string(body)))
		mu.Unlock()
		switch r.URL.Path {
		case "/selfdev/status":
			writeJSON(w, map[string]any{"root": "/w/selfdev", "current": "b2", "builds": []any{}})
		case "/selfdev/switch":
			writeJSON(w, map[string]string{"current": "b2"})
		case "/selfdev/build":
			writeJSON(w, map[string]string{"id": "b3"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer far.Close()
	att := &stubAttacher{attach: func(host, workspace string) (RemoteEndpoint, func(), error) {
		return RemoteEndpoint{Host: host, Workspace: "/w", Addr: far.Listener.Addr().String(), Token: "t"}, nil, nil
	}}
	h := NewHub(HubOptions{Remote: att})
	defer h.Shutdown()
	front := httptest.NewServer(operatorHandler(h))
	defer front.Close()

	resp, err := http.Get(front.URL + "/remotes/selfdev-iter1/selfdev/status")
	if err != nil {
		t.Fatal(err)
	}
	var status struct {
		Current string `json:"current"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || status.Current != "b2" {
		t.Fatalf("status = %d %+v, want the far kernel's current build", resp.StatusCode, status)
	}

	resp, err = http.Post(front.URL+"/remotes/selfdev-iter1/selfdev/switch", "application/json", strings.NewReader(`{"id":"latest"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("switch = %d, want 200", resp.StatusCode)
	}

	resp, err = http.Post(front.URL+"/remotes/selfdev-iter1/selfdev/explode", "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown action = %d, want 404", resp.StatusCode)
	}

	mu.Lock()
	defer mu.Unlock()
	joined := strings.Join(seen, "\n")
	if !strings.Contains(joined, "GET /selfdev/status") {
		t.Fatalf("the far kernel never answered status: %q", joined)
	}
	if !strings.Contains(joined, `POST /selfdev/switch {"id":"latest"}`) {
		t.Fatalf("the far kernel never got the switch: %q", joined)
	}
}

// A supervisor-restarted kernel comes back with a new token and no runtimes.
// The pane must survive that: re-attach, re-open the runtime on the same
// transcript, and send the read again — and keep its own runtime ID, because
// every stream and stored base on this side still names it.
func TestIterationPaneRecoversWhenKernelRestarts(t *testing.T) {
	t.Setenv("REASONIX_HOME", testenv.TempDir(t))
	var reopened atomic.Int32
	var reopens int32
	var mu sync.Mutex
	var reopenBody OpenRequest
	dead := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "runtime gone", http.StatusNotFound)
	}))
	defer dead.Close()
	fresh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/runtimes" {
			reopened.Add(1)
			mu.Lock()
			_ = json.NewDecoder(r.Body).Decode(&reopenBody)
			mu.Unlock()
			writeJSON(w, map[string]string{
				"id": "r2", "base": "/runtimes/r2", "root": "/w", "name": "w", "sessionPath": "/w/s.jsonl",
			})
			return
		}
		writeJSON(w, map[string]string{"path": r.URL.Path})
	}))
	defer fresh.Close()
	att := &stubAttacher{attach: func(host, workspace string) (RemoteEndpoint, func(), error) {
		atomic.AddInt32(&reopens, 1)
		return RemoteEndpoint{
			Host: host, Workspace: "/w", Addr: fresh.Listener.Addr().String(), Token: "new-token",
			Base: "/runtimes/r2", RemoteID: "r2", SessionPath: "/w/s.jsonl",
		}, nil, nil
	}}
	h := NewHub(HubOptions{Remote: att})
	defer h.Shutdown()
	rt, err := h.OpenRemote(RemoteEndpoint{
		Host: "selfdev-iter1", Workspace: "/w", Addr: dead.Listener.Addr().String(), Token: "old-token",
		Base: "/runtimes/r1", RemoteID: "r1", SessionPath: "/w/s.jsonl",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	base := rt.view().Base
	front := httptest.NewServer(operatorHandler(h))
	defer front.Close()

	resp, err := http.Get(front.URL + base + "/status")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("pane read = %d %s, want the reopened kernel to answer", resp.StatusCode, body)
	}
	if !strings.Contains(string(body), "/runtimes/r2/status") {
		t.Fatalf("the read did not reach the reopened runtime: %s", body)
	}
	if rt.view().Base != base {
		t.Fatalf("pane base moved to %q; open streams still name %q", rt.view().Base, base)
	}
	mu.Lock()
	defer mu.Unlock()
	if reopenBody.SessionPath != "/w/s.jsonl" || reopenBody.Root != "/w" {
		t.Fatalf("reopened with %+v, want the pane's transcript", reopenBody)
	}
	if reopened.Load() != 1 || atomic.LoadInt32(&reopens) != 1 {
		t.Fatalf("reopened %d time(s), attached %d time(s), want one of each", reopened.Load(), reopens)
	}
}
