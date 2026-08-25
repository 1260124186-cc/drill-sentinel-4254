package api

import (
	"context"
	"example.com/drill-sentinel/internal/clock"
	"example.com/drill-sentinel/internal/domain"
	"example.com/drill-sentinel/internal/id"
	"example.com/drill-sentinel/internal/service"
	"example.com/drill-sentinel/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDuplicateCheckpointConfirmationIsWorkflowConflict(t *testing.T) {
	engine, drill, checkpoint := confirmedCheckpoint(t)
	h := New(engine).Handler()
	req := httptest.NewRequest(http.MethodPost, "/api/drills/"+drill.ID+"/checkpoints/"+checkpoint.ID+"/confirm", strings.NewReader(`{"actor":"林海"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("duplicate confirmation status=%d want=409 body=%s", rec.Code, rec.Body.String())
	}
}

func confirmedCheckpoint(t *testing.T) (*service.Engine, domain.Drill, domain.Checkpoint) {
	t.Helper()
	e := service.New(store.New(), id.New("confirm"), clock.Fixed{Value: time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)})
	d, err := e.Create(context.Background(), domain.CreateDrillInput{Title: "集合演练", Venue: "东门", Coordinator: "林海"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.AddParticipant(context.Background(), d.ID, domain.AddParticipantInput{Name: "林海", Role: "负责人", Team: "引导", IsLead: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.MarkReady(context.Background(), d.ID, p.ID, domain.Present, "林海"); err != nil {
		t.Fatal(err)
	}
	c, err := e.AddCheckpoint(context.Background(), d.ID, domain.AddCheckpointInput{Title: "引导标识", Area: "东门", Owner: "林海", Critical: true, Sequence: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.Start(context.Background(), d.ID, "林海", 0); err != nil {
		t.Fatal(err)
	}
	if _, err = e.Confirm(context.Background(), d.ID, c.ID, domain.ConfirmCheckpointInput{Actor: "林海"}); err != nil {
		t.Fatal(err)
	}
	return e, d, c
}
