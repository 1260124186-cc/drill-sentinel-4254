package api

import (
	"bytes"
	"context"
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

func closureAPIServer() (*service.Engine, http.Handler) {
	engine := service.New(store.New(), id.New("closure-api"), clock.Fixed{Value: time.Date(2026, 8, 24, 13, 0, 0, 0, time.UTC)})
	return engine, New(engine).Handler()
}
func closureAPISetup(t *testing.T, engine *service.Engine) (domain.Drill, domain.Checkpoint) {
	t.Helper()
	ctx := context.Background()
	drill, err := engine.Create(ctx, domain.CreateDrillInput{Title: "收尾演练", Venue: "南门", Coordinator: "陈默"})
	if err != nil {
		t.Fatal(err)
	}
	lead, err := engine.AddParticipant(ctx, drill.ID, domain.AddParticipantInput{Name: "陈默", Role: "协调", Team: "现场", IsLead: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = engine.MarkReady(ctx, drill.ID, lead.ID, domain.Present, "陈默"); err != nil {
		t.Fatal(err)
	}
	checkpoint, err := engine.AddCheckpoint(ctx, drill.ID, domain.AddCheckpointInput{Title: "疏散通道", Area: "南门", Owner: "陈默", Critical: true, Sequence: 1, Evidence: "现场照片已上传"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = engine.Start(ctx, drill.ID, "陈默", 0); err != nil {
		t.Fatal(err)
	}
	return drill, checkpoint
}
func closureRequest(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}
func TestCloseRequiresFormalConfirmationForCriticalEvidence(t *testing.T) {
	engine, handler := closureAPIServer()
	drill, _ := closureAPISetup(t, engine)
	response := closureRequest(handler, http.MethodPost, "/api/drills/"+drill.ID+"/close", "")
	if response.Code != http.StatusConflict {
		t.Fatalf("close status=%d body=%s want 409", response.Code, response.Body.String())
	}
}
func TestCloseSucceedsAfterCriticalCheckpointConfirmation(t *testing.T) {
	engine, handler := closureAPIServer()
	drill, checkpoint := closureAPISetup(t, engine)
	confirmed := closureRequest(handler, http.MethodPost, "/api/drills/"+drill.ID+"/checkpoints/"+checkpoint.ID+"/confirm", `{"actor":"陈默"}`)
	if confirmed.Code != http.StatusOK {
		t.Fatalf("confirm status=%d body=%s", confirmed.Code, confirmed.Body.String())
	}
	closed := closureRequest(handler, http.MethodPost, "/api/drills/"+drill.ID+"/close", "")
	if closed.Code != http.StatusOK {
		t.Fatalf("close status=%d body=%s", closed.Code, closed.Body.String())
	}
}
