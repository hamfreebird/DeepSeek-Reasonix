package serve

import (
	"encoding/json"
	"net/http"

	"reasonix/internal/platform/selfdev"
)

// registerRemoteSelfDevRoutes lets a pane drive the iteration loop of the
// machine it is open on. The far kernel owns build and switch: the directory a
// build compiles, the store it writes and the supervisor it wakes are that
// machine's, not this window's, so this side only carries the call there.
func (h *Hub) registerRemoteSelfDevRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /remotes/{host}/selfdev/status", h.remoteSelfDevStatus)
	mux.HandleFunc("POST /remotes/{host}/selfdev/{action}", h.remoteSelfDevAction)
}

func (h *Hub) remoteSelfDevStatus(w http.ResponseWriter, r *http.Request) {
	var status selfdev.Status
	if !h.callRemoteSelfDev(w, r, http.MethodGet, "/selfdev/status", nil, &status) {
		return
	}
	writeJSON(w, status)
}

func (h *Hub) remoteSelfDevAction(w http.ResponseWriter, r *http.Request) {
	action := r.PathValue("action")
	switch action {
	case "build", "switch", "rollback":
	default:
		refuse(w, http.StatusNotFound, "selfdev.unknown_action", "no such self-dev action", map[string]any{"action": action})
		return
	}
	var body any
	if action == "switch" {
		var req struct {
			ID string `json:"id"`
		}
		if r.Body != nil {
			_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<10)).Decode(&req)
		}
		if req.ID == "" {
			req.ID = "latest"
		}
		body = req
	}
	var out any
	if !h.callRemoteSelfDev(w, r, http.MethodPost, "/selfdev/"+action, body, &out) {
		return
	}
	writeJSON(w, out)
}

// callRemoteSelfDev reaches the kernel behind a pane and answers its refusal
// with one of this side's own. The endpoint is taken through the same attacher
// a pane uses, so a local entry re-reads its token exactly as a reopen would.
func (h *Hub) callRemoteSelfDev(w http.ResponseWriter, r *http.Request, method, path string, body, out any) bool {
	if h.opts.Remote == nil {
		refuse(w, http.StatusNotImplemented, "remote.unavailable", "this kernel cannot reach other machines", nil)
		return false
	}
	host := r.PathValue("host")
	ep, release, err := h.opts.Remote.Attach(r.Context(), host, "")
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return false
	}
	if release != nil {
		defer release()
	}
	if iterLocalIteration(ep.Host) {
		ep.Origin = "http://" + ep.Addr
	}
	if err := farRequest(r.Context(), ep, method, path, body, out); err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return false
	}
	return true
}
