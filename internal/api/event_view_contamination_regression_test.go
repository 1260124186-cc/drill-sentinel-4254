package api

import (
	"context"
	"example.com/drill-sentinel/internal/clock"
	"example.com/drill-sentinel/internal/domain"
	"example.com/drill-sentinel/internal/id"
	"example.com/drill-sentinel/internal/service"
	"example.com/drill-sentinel/internal/store"
	"testing"
	"time"
)

func TestEventViewRetainsTimelineForRequestedDrill(t *testing.T) {
	engine := service.New(store.New(), id.New("timeline"), clock.Fixed{Value: time.Date(2026, 8, 24, 11, 0, 0, 0, time.UTC)})
	a, err := engine.Create(context.Background(), domain.CreateDrillInput{Title: "A", Venue: "North", Coordinator: "A"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := engine.Create(context.Background(), domain.CreateDrillInput{Title: "B", Venue: "East", Coordinator: "B"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := engine.Events(context.Background(), a.ID)
	if err != nil || len(got) != 1 {
		t.Fatalf("first view = %#v, %v", got, err)
	}
	got, err = engine.Events(context.Background(), b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].DrillID != b.ID {
		t.Fatalf("requested %s but got %#v", b.ID, got)
	}
}
