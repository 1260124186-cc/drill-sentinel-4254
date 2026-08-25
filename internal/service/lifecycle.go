package service

import (
	"context"
	"example.com/drill-sentinel/internal/domain"
)

func (e *Engine) Start(ctx context.Context, id, actor string, expected int) (domain.Drill, error) {
	return e.transition(ctx, id, actor, domain.Running, expected, "演练已启动")
}
func (e *Engine) Pause(ctx context.Context, id, actor string, expected int) (domain.Drill, error) {
	return e.transition(ctx, id, actor, domain.Paused, expected, "演练已暂停")
}
func (e *Engine) Resume(ctx context.Context, id, actor string, expected int) (domain.Drill, error) {
	return e.transition(ctx, id, actor, domain.Running, expected, "演练已恢复")
}
func (e *Engine) Close(ctx context.Context, id, actor string, expected int) (domain.Drill, error) {
	return e.transition(ctx, id, actor, domain.Closed, expected, "演练已结束")
}
func (e *Engine) transition(ctx context.Context, id, actor string, next domain.Status, expected int, summary string) (domain.Drill, error) {
	d, err := e.store.Drill(id)
	if err != nil {
		return domain.Drill{}, err
	}
	if err = domain.RequireRevision(expected, d.Revision); err != nil {
		return domain.Drill{}, err
	}
	if !domain.CanTransition(d.Status, next) {
		return domain.Drill{}, domain.ErrTransition
	}
	s, err := e.store.Snapshot(id)
	if err != nil {
		return domain.Drill{}, err
	}
	if d.Status == domain.Preparing && !domain.HasReadyLead(s.Participants) {
		return domain.Drill{}, domain.ErrReadiness
	}
	closureCheckpoints := domain.ClosureCheckpoints(s.Checkpoints)
	if next == domain.Closed && !domain.CanClose(closureCheckpoints) {
		return domain.Drill{}, domain.ErrCritical
	}
	previous := d.Status
	now := e.clock.Now()
	d.Status = next
	d.Revision++
	d.UpdatedAt = now
	if next == domain.Running {
		d.StartedAt = &now
	}
	if next == domain.Closed {
		d.ClosedAt = &now
	}
	if err = e.store.Update(d, expected); err != nil {
		return domain.Drill{}, err
	}
	if err = e.record(ctx, id, "transition", actor, summary, string(previous), string(next), d.Revision); err != nil {
		return domain.Drill{}, err
	}
	return d, nil
}
