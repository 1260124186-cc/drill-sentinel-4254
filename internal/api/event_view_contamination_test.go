package api

import (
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

func TestEventsDoNotLeakAcrossViewedDrills(t *testing.T) {
	engine := service.New(store.New(), id.New("events"), clock.Fixed{Value: time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)})
	first, err := engine.Create(context.Background(), domain.CreateDrillInput{Title: "北门疏散", Venue: "北门", Coordinator: "林海"})
	if err != nil {
		t.Fatal(err)
	}
	second, err := engine.Create(context.Background(), domain.CreateDrillInput{Title: "东门集结", Venue: "东门", Coordinator: "周岚"})
	if err != nil {
		t.Fatal(err)
	}
	h := New(engine).Handler()

	firstEvents := requestEvents(t, h, first.ID)
	if len(firstEvents) != 1 || firstEvents[0].DrillID != first.ID {
		t.Fatalf("first drill timeline = %#v", firstEvents)
	}
	secondEvents := requestEvents(t, h, second.ID)
	if len(secondEvents) != 1 || secondEvents[0].DrillID != second.ID {
		t.Fatalf("second drill timeline leaked prior drill data: %#v", secondEvents)
	}
}

func requestEvents(t *testing.T, h http.Handler, id string) []domain.Event {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/drills/"+id+"/events", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET events status=%d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Data struct {
			Events []domain.Event `json:"events"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	return body.Data.Events
}
