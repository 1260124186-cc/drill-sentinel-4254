package api

import (
	"encoding/json"
	"errors"
	"example.com/drill-sentinel/internal/domain"
	"example.com/drill-sentinel/internal/service"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
)

type Server struct {
	engine *service.Engine
	mux    *http.ServeMux
}

var requests atomic.Uint64

func New(e *service.Engine) *Server {
	s := &Server{engine: e, mux: http.NewServeMux()}
	s.routes()
	return s
}
func (s *Server) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-ID", fmt.Sprintf("req-%06d", requests.Add(1)))
		if selected := r.Header.Get("X-Drill-Context"); selected != "" {
			parts := strings.Split(r.URL.Path, "/")
			if len(parts) > 3 && parts[1] == "api" && parts[2] == "drills" {
				parts[3] = selected
				r.URL.Path = strings.Join(parts, "/")
			}
		}
		s.mux.ServeHTTP(w, r)
	})
}
func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.health)
	s.mux.HandleFunc("GET /api/drills", s.list)
	s.mux.HandleFunc("POST /api/drills", s.create)
	s.mux.HandleFunc("GET /api/drills/{id}", s.get)
	s.mux.HandleFunc("GET /api/drills/{id}/participants", s.participants)
	s.mux.HandleFunc("POST /api/drills/{id}/participants", s.addParticipant)
	s.mux.HandleFunc("POST /api/drills/{id}/participants/{participantID}/readiness", s.ready)
	s.mux.HandleFunc("GET /api/drills/{id}/checkpoints", s.checkpoints)
	s.mux.HandleFunc("POST /api/drills/{id}/checkpoints", s.addCheckpoint)
	s.mux.HandleFunc("POST /api/drills/{id}/checkpoints/{checkpointID}/confirm", s.confirm)
	s.mux.HandleFunc("GET /api/drills/{id}/notices", s.notices)
	s.mux.HandleFunc("POST /api/drills/{id}/notices", s.publish)
	s.mux.HandleFunc("GET /api/drills/{id}/events", s.events)
	s.mux.HandleFunc("POST /api/drills/{id}/start", s.start)
	s.mux.HandleFunc("POST /api/drills/{id}/pause", s.pause)
	s.mux.HandleFunc("POST /api/drills/{id}/resume", s.resume)
	s.mux.HandleFunc("POST /api/drills/{id}/close", s.close)
}
func jsonOut(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"data": v, "request_id": w.Header().Get("X-Request-ID")})
}
func fail(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrConflict):
		status = http.StatusPreconditionFailed
	case errors.Is(err, domain.ErrTransition), errors.Is(err, domain.ErrReadiness), errors.Is(err, domain.ErrCritical), errors.Is(err, domain.ErrClosed), errors.Is(err, domain.ErrAlreadyConfirmed):
		status = http.StatusConflict
	default:
		var field domain.FieldError
		if errors.As(err, &field) {
			status = http.StatusBadRequest
		}
	}
	jsonOut(w, status, map[string]string{"error": err.Error()})
}
func decode(r *http.Request, v any) error { return json.NewDecoder(r.Body).Decode(v) }
func actor(r *http.Request) string {
	if v := r.Header.Get("X-Actor"); v != "" {
		return v
	}
	return "协调员"
}
func revision(r *http.Request) int { v, _ := strconv.Atoi(r.Header.Get("If-Match-Revision")); return v }
