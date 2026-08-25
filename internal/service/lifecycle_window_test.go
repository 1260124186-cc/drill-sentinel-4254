package service

import (
	"context"
	"example.com/drill-sentinel/internal/clock"
	"example.com/drill-sentinel/internal/domain"
	"example.com/drill-sentinel/internal/id"
	"example.com/drill-sentinel/internal/store"
	"testing"
	"time"
)

func windowEngine() *Engine {
	return New(store.New(), id.New("window"), clock.Fixed{Value: time.Date(2026, 8, 24, 14, 0, 0, 0, time.UTC)})
}
func runningWindowDrill(t *testing.T, e *Engine) (domain.Drill, domain.Checkpoint, time.Time) {
	t.Helper()
	ctx := context.Background()
	d, err := e.Create(ctx, domain.CreateDrillInput{Title: "时间窗口演练", Venue: "北门", Coordinator: "韩松"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.AddParticipant(ctx, d.ID, domain.AddParticipantInput{Name: "韩松", Role: "协调", Team: "保障", IsLead: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.MarkReady(ctx, d.ID, p.ID, domain.Present, "韩松"); err != nil {
		t.Fatal(err)
	}
	c, err := e.AddCheckpoint(ctx, d.ID, domain.AddCheckpointInput{Title: "现场清点", Area: "北门", Owner: "韩松", Critical: true, Sequence: 1})
	if err != nil {
		t.Fatal(err)
	}
	started, err := e.Start(ctx, d.ID, "韩松", 0)
	if err != nil {
		t.Fatal(err)
	}
	if started.StartedAt == nil {
		t.Fatal("started_at missing after start")
	}
	return d, c, *started.StartedAt
}
func TestPausedDrillRetainsOriginalStartWindow(t *testing.T) {
	ctx := context.Background()
	e := windowEngine()
	d, _, startedAt := runningWindowDrill(t, e)
	if _, err := e.Pause(ctx, d.ID, "韩松", 0); err != nil {
		t.Fatal(err)
	}
	snapshot, err := e.Snapshot(ctx, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Drill.StartedAt == nil || !snapshot.Drill.StartedAt.Equal(startedAt) {
		t.Fatalf("paused started_at=%v want %s", snapshot.Drill.StartedAt, startedAt)
	}
}
func TestClosedDrillRetainsOriginalStartWindow(t *testing.T) {
	ctx := context.Background()
	e := windowEngine()
	d, c, startedAt := runningWindowDrill(t, e)
	if _, err := e.Confirm(ctx, d.ID, c.ID, domain.ConfirmCheckpointInput{Actor: "韩松"}); err != nil {
		t.Fatal(err)
	}
	closed, err := e.Close(ctx, d.ID, "韩松", 0)
	if err != nil {
		t.Fatal(err)
	}
	if closed.ClosedAt == nil {
		t.Fatal("closed_at missing")
	}
	snapshot, err := e.Snapshot(ctx, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Drill.StartedAt == nil || !snapshot.Drill.StartedAt.Equal(startedAt) {
		t.Fatalf("closed started_at=%v want %s", snapshot.Drill.StartedAt, startedAt)
	}
}
