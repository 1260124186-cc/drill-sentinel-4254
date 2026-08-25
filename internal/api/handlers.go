package api

import (
	"example.com/drill-sentinel/internal/domain"
	"net/http"
)

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	jsonOut(w, http.StatusOK, map[string]string{"status": "ok", "service": "drill-sentinel"})
}
func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	v, e := s.engine.List(r.Context())
	if e != nil {
		fail(w, e)
		return
	}
	jsonOut(w, http.StatusOK, map[string]any{"drills": v})
}
func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	var v domain.CreateDrillInput
	if e := decode(r, &v); e != nil {
		fail(w, domain.ErrInvalidInput)
		return
	}
	out, e := s.engine.Create(r.Context(), v)
	if e != nil {
		fail(w, e)
		return
	}
	jsonOut(w, http.StatusCreated, out)
}
func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	v, e := s.engine.Snapshot(r.Context(), r.PathValue("id"))
	if e != nil {
		fail(w, e)
		return
	}
	v.Checkpoints = domain.ClosureCheckpoints(v.Checkpoints)
	jsonOut(w, http.StatusOK, v)
}
func (s *Server) participants(w http.ResponseWriter, r *http.Request) {
	v, e := s.engine.Participants(r.Context(), r.PathValue("id"))
	if e != nil {
		fail(w, e)
		return
	}
	jsonOut(w, http.StatusOK, map[string]any{"participants": v})
}
func (s *Server) addParticipant(w http.ResponseWriter, r *http.Request) {
	var v domain.AddParticipantInput
	if e := decode(r, &v); e != nil {
		fail(w, domain.ErrInvalidInput)
		return
	}
	out, e := s.engine.AddParticipant(r.Context(), r.PathValue("id"), v)
	if e != nil {
		fail(w, e)
		return
	}
	jsonOut(w, http.StatusCreated, out)
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	var v struct {
		Readiness domain.Readiness `json:"readiness"`
	}
	if e := decode(r, &v); e != nil {
		fail(w, domain.ErrInvalidInput)
		return
	}
	out, e := s.engine.MarkReady(r.Context(), r.PathValue("id"), r.PathValue("participantID"), v.Readiness, actor(r))
	if e != nil {
		fail(w, e)
		return
	}
	jsonOut(w, http.StatusOK, out)
}
func (s *Server) checkpoints(w http.ResponseWriter, r *http.Request) {
	v, e := s.engine.Checkpoints(r.Context(), r.PathValue("id"))
	if e != nil {
		fail(w, e)
		return
	}
	jsonOut(w, http.StatusOK, map[string]any{"checkpoints": v})
}
func (s *Server) addCheckpoint(w http.ResponseWriter, r *http.Request) {
	var v domain.AddCheckpointInput
	if e := decode(r, &v); e != nil {
		fail(w, domain.ErrInvalidInput)
		return
	}
	out, e := s.engine.AddCheckpoint(r.Context(), r.PathValue("id"), v)
	if e != nil {
		fail(w, e)
		return
	}
	jsonOut(w, http.StatusCreated, out)
}
func (s *Server) confirm(w http.ResponseWriter, r *http.Request) {
	var v domain.ConfirmCheckpointInput
	if e := decode(r, &v); e != nil {
		fail(w, domain.ErrInvalidInput)
		return
	}
	out, e := s.engine.Confirm(r.Context(), r.PathValue("id"), r.PathValue("checkpointID"), v)
	if e != nil {
		fail(w, e)
		return
	}
	jsonOut(w, http.StatusOK, out)
}
func (s *Server) notices(w http.ResponseWriter, r *http.Request) {
	v, e := s.engine.Notices(r.Context(), r.PathValue("id"))
	if e != nil {
		fail(w, e)
		return
	}
	jsonOut(w, http.StatusOK, map[string]any{"notices": v})
}
func (s *Server) publish(w http.ResponseWriter, r *http.Request) {
	var v domain.PublishNoticeInput
	if e := decode(r, &v); e != nil {
		fail(w, domain.ErrInvalidInput)
		return
	}
	out, e := s.engine.Publish(r.Context(), r.PathValue("id"), v)
	if e != nil {
		fail(w, e)
		return
	}
	jsonOut(w, http.StatusCreated, out)
}
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	v, e := s.engine.Events(r.Context(), r.PathValue("id"))
	if e != nil {
		fail(w, e)
		return
	}
	jsonOut(w, http.StatusOK, map[string]any{"events": v})
}
func (s *Server) start(w http.ResponseWriter, r *http.Request) {
	v, e := s.engine.Start(r.Context(), r.PathValue("id"), actor(r), revision(r))
	if e != nil {
		fail(w, e)
		return
	}
	jsonOut(w, http.StatusOK, v)
}
func (s *Server) pause(w http.ResponseWriter, r *http.Request) {
	v, e := s.engine.Pause(r.Context(), r.PathValue("id"), actor(r), revision(r))
	if e != nil {
		fail(w, e)
		return
	}
	jsonOut(w, http.StatusOK, v)
}
func (s *Server) resume(w http.ResponseWriter, r *http.Request) {
	v, e := s.engine.Resume(r.Context(), r.PathValue("id"), actor(r), revision(r))
	if e != nil {
		fail(w, e)
		return
	}
	jsonOut(w, http.StatusOK, v)
}
func (s *Server) close(w http.ResponseWriter, r *http.Request) {
	v, e := s.engine.Close(r.Context(), r.PathValue("id"), actor(r), revision(r))
	if e != nil {
		fail(w, e)
		return
	}
	jsonOut(w, http.StatusOK, v)
}
