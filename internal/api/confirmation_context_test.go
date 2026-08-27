package api

import (
	"bytes"
	"context"
	"encoding/json"
	"example.com/drill-sentinel/internal/clock"
	"example.com/drill-sentinel/internal/domain"
	"example.com/drill-sentinel/internal/id"
	"example.com/drill-sentinel/internal/service"
	"example.com/drill-sentinel/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func contextServer(t *testing.T) (*service.Engine, http.Handler) {
	t.Helper()
	e := service.New(store.New(), id.New("context"), clock.Fixed{Value: time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)})
	return e, New(e).Handler()
}
func readyAPI(t *testing.T, e *service.Engine, title string) domain.Drill {
	t.Helper()
	ctx := context.Background()
	d, err := e.Create(ctx, domain.CreateDrillInput{Title: title, Venue: "东门", Coordinator: "叶青"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.AddParticipant(ctx, d.ID, domain.AddParticipantInput{Name: "叶青", Role: "协调", Team: "引导", IsLead: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.MarkReady(ctx, d.ID, p.ID, domain.Present, "叶青"); err != nil {
		t.Fatal(err)
	}
	if _, err = e.Start(ctx, d.ID, "叶青", 0); err != nil {
		t.Fatal(err)
	}
	return d
}
func confirmationRequest(t *testing.T, h http.Handler, path, contextID string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(`{"actor":"叶青"}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Drill-Context", contextID)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func TestConfirmationRouteCannotOverrideDrillPath(t *testing.T) {
	ctx := context.Background()
	e, h := contextServer(t)
	first := readyAPI(t, e, "甲演练")
	second := readyAPI(t, e, "乙演练")
	foreign, err := e.AddCheckpoint(ctx, second.ID, domain.AddCheckpointInput{Title: "乙检查点", Area: "西门", Owner: "周岚", Critical: true, Sequence: 1})
	if err != nil {
		t.Fatal(err)
	}
	w := confirmationRequest(t, h, "/api/drills/"+first.ID+"/checkpoints/"+foreign.ID+"/confirm", second.ID)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status=%d body=%s want 404", w.Code, w.Body.String())
	}
	snapshot, err := e.Snapshot(ctx, second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Checkpoints[0].State != domain.Pending {
		t.Fatalf("foreign checkpoint changed: %s", snapshot.Checkpoints[0].State)
	}
}
func TestConfirmationRouteUsesPathDrillForNormalRequest(t *testing.T) {
	ctx := context.Background()
	e, h := contextServer(t)
	d := readyAPI(t, e, "本场演练")
	c, err := e.AddCheckpoint(ctx, d.ID, domain.AddCheckpointInput{Title: "本场检查点", Area: "东门", Owner: "叶青", Critical: true, Sequence: 1})
	if err != nil {
		t.Fatal(err)
	}
	w := confirmationRequest(t, h, "/api/drills/"+d.ID+"/checkpoints/"+c.ID+"/confirm", d.ID)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	snapshot, err := e.Snapshot(ctx, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Checkpoints[0].State != domain.Confirmed {
		t.Fatalf("checkpoint=%s", snapshot.Checkpoints[0].State)
	}
}
