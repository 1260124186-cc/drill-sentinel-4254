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

func TestLifecycle(t *testing.T) {
	now := time.Date(2026, 8, 24, 10, 0, 0, 0, time.UTC)
	e := New(store.New(), id.New("test"), clock.Fixed{Value: now})
	d, err := e.Create(context.Background(), domain.CreateDrillInput{Title: "集结演练", Venue: "东门", Coordinator: "叶青"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.AddParticipant(context.Background(), d.ID, domain.AddParticipantInput{Name: "叶青", Role: "协调", Team: "引导", IsLead: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.MarkReady(context.Background(), d.ID, p.ID, domain.Present, "叶青"); err != nil {
		t.Fatal(err)
	}
	c, err := e.AddCheckpoint(context.Background(), d.ID, domain.AddCheckpointInput{Title: "集合引导", Area: "东门", Owner: "叶青", Critical: true, Sequence: 1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.Start(context.Background(), d.ID, "叶青", 0); err != nil {
		t.Fatal(err)
	}
	if _, err = e.Confirm(context.Background(), d.ID, c.ID, domain.ConfirmCheckpointInput{Actor: "叶青"}); err != nil {
		t.Fatal(err)
	}
	closed, err := e.Close(context.Background(), d.ID, "叶青", 0)
	if err != nil {
		t.Fatal(err)
	}
	if closed.Status != domain.Closed {
		t.Fatal("drill should close")
	}
}
