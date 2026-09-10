package dashboard

import (
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"time"
)

//go:embed web/*
var webFS embed.FS

type Server struct {
	selector WanSelector
	scenario string
	mux      *http.ServeMux
}

func NewServer(selector WanSelector, scenario string) http.Handler {
	s := &Server{selector: selector, scenario: scenario, mux: http.NewServeMux()}
	s.routes()
	return s.mux
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})
	s.mux.HandleFunc("GET /api/state", s.handleState)
	s.mux.HandleFunc("POST /api/select/{target}", s.handleSelect)

	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		panic(err)
	}
	s.mux.Handle("/", http.FileServer(http.FS(sub)))
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	snapshot, err := s.selector.State(r.Context())
	if err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
		return
	}

	state := DashboardState{
		GeneratedAt:   time.Now().UTC(),
		Mode:          "demo",
		Scenario:      s.scenario,
		Provider:      snapshot.Provider,
		ActiveWAN:     snapshot.Active,
		LastAction:    snapshot.LastAction,
		SafetyMessage: "Public demo: mock state only. No router commands, credentials, or live endpoints are available.",
		Wans: []WanStatus{
			{ID: WanISPA, Name: WanISPA.Label(), Role: "primary candidate", Status: StatusNormal, Active: snapshot.Active == WanISPA, Detail: "sanitized demo uplink"},
			{ID: WanISPB, Name: WanISPB.Label(), Role: "secondary candidate", Status: StatusNormal, Active: snapshot.Active == WanISPB, Detail: "sanitized demo uplink"},
		},
		Services: []ServiceStatus{
			{Name: "road-warrior VPN", Role: "remote management", Status: StatusNormal, Detail: "authenticated VPN boundary"},
			{Name: "VPN-only LAN", Role: "fail-closed egress", Status: StatusNormal, Detail: "192.168.20.0/24 (documentation example)"},
			{Name: "hypervisor", Role: "home-lab workloads", Status: StatusNormal, Detail: "192.168.10.20 (documentation example)"},
		},
	}

	if s.scenario == "fail-isp-a" {
		state.Wans[0].Status = StatusDown
		state.Wans[0].Detail = "simulated health-check failure"
	}
	if s.scenario == "fail-isp-b" {
		state.Wans[1].Status = StatusDown
		state.Wans[1].Detail = "simulated health-check failure"
	}
	writeJSON(w, http.StatusOK, state)
}

func (s *Server) handleSelect(w http.ResponseWriter, r *http.Request) {
	target, err := ParseWanTarget(r.PathValue("target"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	action, err := s.selector.Select(r.Context(), target)
	if err != nil {
		status := http.StatusConflict
		if errors.Is(err, ErrProductionDisabled) {
			status = http.StatusForbidden
		}
		writeJSON(w, status, action)
		return
	}
	writeJSON(w, http.StatusOK, action)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
