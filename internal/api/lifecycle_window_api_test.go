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

type lifecycleResponse struct {
	Data struct {
		Drill domain.Drill `json:"drill"`
	} `json:"data"`
}

func lifecycleAPIServer() (*service.Engine, http.Handler) {
	engine := service.New(store.New(), id.New("window-api"), clock.Fixed{Value: time.Date(2026, 8, 24, 14, 0, 0, 0, time.UTC)})
	return engine, New(engine).Handler()
}
func runningAPIDrill(t *testing.T, engine *service.Engine) (domain.Drill, domain.Checkpoint, time.Time) {
	t.Helper()
	ctx := context.Background()
	drill, err := engine.Create(ctx, domain.CreateDrillInput{Title: "时间窗口演练", Venue: "北门", Coordinator: "韩松"})
	if err != nil {
		t.Fatal(err)
	}
	lead, err := engine.AddParticipant(ctx, drill.ID, domain.AddParticipantInput{Name: "韩松", Role: "协调", Team: "保障", IsLead: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = engine.MarkReady(ctx, drill.ID, lead.ID, domain.Present, "韩松"); err != nil {
		t.Fatal(err)
	}
	checkpoint, err := engine.AddCheckpoint(ctx, drill.ID, domain.AddCheckpointInput{Title: "现场清点", Area: "北门", Owner: "韩松", Critical: true, Sequence: 1})
	if err != nil {
		t.Fatal(err)
	}
	started, err := engine.Start(ctx, drill.ID, "韩松", 0)
	if err != nil {
		t.Fatal(err)
	}
	return drill, checkpoint, *started.StartedAt
}
func lifecycleRequest(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}
func readDrill(t *testing.T, handler http.Handler, id string) domain.Drill {
	t.Helper()
	response := lifecycleRequest(handler, http.MethodGet, "/api/drills/"+id, "")
	if response.Code != http.StatusOK {
		t.Fatalf("get status=%d body=%s", response.Code, response.Body.String())
	}
	var payload lifecycleResponse
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	return payload.Data.Drill
}
func TestPausedDrillRetainsOriginalStartWindow(t *testing.T) {
	engine, handler := lifecycleAPIServer()
	drill, _, startedAt := runningAPIDrill(t, engine)
	paused := lifecycleRequest(handler, http.MethodPost, "/api/drills/"+drill.ID+"/pause", "")
	if paused.Code != http.StatusOK {
		t.Fatalf("pause status=%d body=%s", paused.Code, paused.Body.String())
	}
	got := readDrill(t, handler, drill.ID)
	if got.StartedAt == nil || !got.StartedAt.Equal(startedAt) {
		t.Fatalf("paused started_at=%v want %s", got.StartedAt, startedAt)
	}
}
func TestClosedDrillRetainsOriginalStartWindow(t *testing.T) {
	engine, handler := lifecycleAPIServer()
	drill, checkpoint, startedAt := runningAPIDrill(t, engine)
	confirmed := lifecycleRequest(handler, http.MethodPost, "/api/drills/"+drill.ID+"/checkpoints/"+checkpoint.ID+"/confirm", `{"actor":"韩松"}`)
	if confirmed.Code != http.StatusOK {
		t.Fatalf("confirm status=%d body=%s", confirmed.Code, confirmed.Body.String())
	}
	closed := lifecycleRequest(handler, http.MethodPost, "/api/drills/"+drill.ID+"/close", "")
	if closed.Code != http.StatusOK {
		t.Fatalf("close status=%d body=%s", closed.Code, closed.Body.String())
	}
	got := readDrill(t, handler, drill.ID)
	if got.ClosedAt == nil {
		t.Fatal("closed_at missing")
	}
	if got.StartedAt == nil || !got.StartedAt.Equal(startedAt) {
		t.Fatalf("closed started_at=%v want %s", got.StartedAt, startedAt)
	}
}
