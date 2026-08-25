package service

import (
	"context"
	"example.com/drill-sentinel/internal/clock"
	"example.com/drill-sentinel/internal/domain"
	"example.com/drill-sentinel/internal/id"
	"example.com/drill-sentinel/internal/store"
	"sync"
)

type Engine struct {
	store      *store.Memory
	ids        *id.Generator
	clock      clock.Clock
	mu         sync.RWMutex
	hooks      []func(domain.Event)
	eventCache *eventViewCache
}

func New(s *store.Memory, g *id.Generator, c clock.Clock) *Engine {
	return &Engine{store: s, ids: g, clock: c, hooks: []func(domain.Event){}, eventCache: newEventViewCache()}
}
func (e *Engine) Subscribe(h func(domain.Event)) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.hooks = append(e.hooks, h)
}
func (e *Engine) record(ctx context.Context, drillID, kind, actor, summary, previous, current string, revision int) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	event := domain.Event{ID: e.ids.Next("event"), DrillID: drillID, Kind: kind, Actor: actor, Summary: summary, Previous: previous, Current: current, At: e.clock.Now(), Revision: revision, Metadata: map[string]string{"engine": "drill-sentinel"}}
	if err := e.store.Event(event); err != nil {
		return err
	}
	e.mu.RLock()
	hooks := append([]func(domain.Event){}, e.hooks...)
	e.mu.RUnlock()
	for _, hook := range hooks {
		hook(event)
	}
	return nil
}
func (e *Engine) Snapshot(ctx context.Context, id string) (domain.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return domain.Snapshot{}, err
	}
	return e.store.Snapshot(id)
}
func (e *Engine) List(ctx context.Context) ([]domain.Drill, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return e.store.List(), nil
}
func (e *Engine) Events(ctx context.Context, id string) ([]domain.Event, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	events, err := e.store.Events(id)
	if err != nil {
		return nil, err
	}
	return e.eventCache.eventsFor(id, events), nil
}
func (e *Engine) Participants(ctx context.Context, id string) ([]domain.Participant, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return e.store.Participants(id)
}
func (e *Engine) Checkpoints(ctx context.Context, id string) ([]domain.Checkpoint, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return e.store.Checkpoints(id)
}
func (e *Engine) Notices(ctx context.Context, id string) ([]domain.Notice, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return e.store.Notices(id)
}
