package service

import (
	"context"
	"errors"
	"example.com/drill-sentinel/internal/clock"
	"example.com/drill-sentinel/internal/domain"
	"example.com/drill-sentinel/internal/id"
	"example.com/drill-sentinel/internal/store"
	"testing"
	"time"
)

func closureEngine() *Engine {
	return New(store.New(), id.New("closure"), clock.Fixed{Value: time.Date(2026, 8, 24, 13, 0, 0, 0, time.UTC)})
}
func closingDrill(t *testing.T, e *Engine) (domain.Drill, domain.Checkpoint) {
	t.Helper()
	ctx := context.Background()
	d, err := e.Create(ctx, domain.CreateDrillInput{Title: "收尾演练", Venue: "南门", Coordinator: "陈默"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.AddParticipant(ctx, d.ID, domain.AddParticipantInput{Name: "陈默", Role: "协调", Team: "现场", IsLead: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.MarkReady(ctx, d.ID, p.ID, domain.Present, "陈默"); err != nil {
		t.Fatal(err)
	}
	c, err := e.AddCheckpoint(ctx, d.ID, domain.AddCheckpointInput{Title: "疏散通道", Area: "南门", Owner: "陈默", Critical: true, Sequence: 1, Evidence: "现场照片已上传"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.Start(ctx, d.ID, "陈默", 0); err != nil {
		t.Fatal(err)
	}
	return d, c
}
func TestCloseRequiresFormalConfirmationForCriticalEvidence(t *testing.T) {
	ctx := context.Background()
	e := closureEngine()
	d, _ := closingDrill(t, e)
	_, err := e.Close(ctx, d.ID, "陈默", 0)
	if !errors.Is(err, domain.ErrCritical) {
		t.Fatalf("close with evidence but no confirmation error=%v want ErrCritical", err)
	}
	snapshot, err := e.Snapshot(ctx, d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Checkpoints[0].State != domain.Pending {
		t.Fatalf("evidence must not change checkpoint state: %s", snapshot.Checkpoints[0].State)
	}
}
func TestCloseSucceedsAfterCriticalCheckpointConfirmation(t *testing.T) {
	ctx := context.Background()
	e := closureEngine()
	d, c := closingDrill(t, e)
	if _, err := e.Confirm(ctx, d.ID, c.ID, domain.ConfirmCheckpointInput{Actor: "陈默"}); err != nil {
		t.Fatal(err)
	}
	closed, err := e.Close(ctx, d.ID, "陈默", 0)
	if err != nil {
		t.Fatal(err)
	}
	if closed.Status != domain.Closed {
		t.Fatalf("status=%s want closed", closed.Status)
	}
}
