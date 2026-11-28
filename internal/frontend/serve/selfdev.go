package serve

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"

	"reasonix/internal/contract/config"
	"reasonix/internal/platform/selfdev"
)

func selfDevLayout() selfdev.Layout {
	return selfdev.Layout{Root: filepath.Join(config.ReasonixHomeDir(), "selfdev")}
}

func (s *Server) registerSelfDevRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /selfdev/status", s.selfDevStatus)
	mux.HandleFunc("POST /selfdev/build", s.selfDevBuild)
	mux.HandleFunc("POST /selfdev/switch", s.selfDevSwitch)
	mux.HandleFunc("POST /selfdev/rollback", s.selfDevRollback)
}

func (s *Server) selfDevStatus(w http.ResponseWriter, _ *http.Request) {
	status, err := selfDevLayout().Status()
	if err != nil {
		writeSelfDevError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, status)
}

func (s *Server) selfDevBuild(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Dir string `json:"dir"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	if req.Dir == "" {
		wd, err := os.Getwd()
		if err != nil {
			writeSelfDevError(w, http.StatusInternalServerError, err)
			return
		}
		req.Dir = wd
	}
	info, err := selfDevLayout().Build(r.Context(), selfdev.BuildRequest{
		SourceDir: req.Dir,
		Version:   "dev",
		Stderr:    os.Stderr,
	})
	if err != nil {
		writeSelfDevError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, info)
}

func (s *Server) selfDevSwitch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	layout := selfDevLayout()
	if req.ID == "" || req.ID == "latest" {
		builds, err := layout.Builds()
		if err != nil || len(builds) == 0 {
			writeSelfDevError(w, http.StatusConflict, errors.New("selfdev: no builds"))
			return
		}
		req.ID = builds[0].ID
	}
	if err := layout.Activate(req.ID, true); err != nil {
		writeSelfDevError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, map[string]string{"current": req.ID})
}

func (s *Server) selfDevRollback(w http.ResponseWriter, _ *http.Request) {
	id, err := selfDevLayout().Rollback()
	if err != nil {
		writeSelfDevError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, map[string]string{"current": id})
}

func writeSelfDevError(w http.ResponseWriter, status int, err error) {
	refuse(w, status, "internal.failed", err.Error(), nil)
}
