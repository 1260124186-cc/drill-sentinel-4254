package service

import (
	"context"
	"example.com/drill-sentinel/internal/domain"
)

func (e *Engine) Create(ctx context.Context, input domain.CreateDrillInput) (domain.Drill, error) {
	if err := domain.ValidateDrill(input); err != nil {
		return domain.Drill{}, err
	}
	now := e.clock.Now()
	d := domain.Drill{ID: e.ids.Next("drill"), Title: input.Title, Venue: input.Venue, Scenario: input.Scenario, Coordinator: input.Coordinator, Status: domain.Preparing, Revision: 1, CreatedAt: now, UpdatedAt: now, Tags: append([]string(nil), input.Tags...), Notes: input.Notes}
	if err := e.store.Create(d); err != nil {
		return domain.Drill{}, err
	}
	if err := e.record(ctx, d.ID, "created", input.Coordinator, "演练已创建", "", string(d.Status), d.Revision); err != nil {
		return domain.Drill{}, err
	}
	return d, nil
}
func (e *Engine) AddParticipant(ctx context.Context, id string, input domain.AddParticipantInput) (domain.Participant, error) {
	if err := domain.ValidateParticipant(input); err != nil {
		return domain.Participant{}, err
	}
	d, err := e.store.Drill(id)
	if err != nil {
		return domain.Participant{}, err
	}
	if d.Status == domain.Closed {
		return domain.Participant{}, domain.ErrClosed
	}
	now := e.clock.Now()
	p := domain.Participant{ID: e.ids.Next("participant"), DrillID: id, Name: input.Name, Role: input.Role, Team: input.Team, Contact: input.Contact, Readiness: domain.Unknown, IsLead: input.IsLead, CanAcknowledge: input.CanAcknowledge, CreatedAt: now, UpdatedAt: now}
	if err = e.store.PutParticipant(p); err != nil {
		return domain.Participant{}, err
	}
	d.ParticipantCount++
	d.Revision++
	d.UpdatedAt = now
	if err = e.store.Update(d, d.Revision-1); err != nil {
		return domain.Participant{}, err
	}
	if err = e.record(ctx, id, "participant_added", input.Name, "参与者已登记", "", p.ID, d.Revision); err != nil {
		return domain.Participant{}, err
	}
	return p, nil
}
func (e *Engine) MarkReady(ctx context.Context, id, participantID string, value domain.Readiness, actor string) (domain.Participant, error) {
	items, err := e.store.Participants(id)
	if err != nil {
		return domain.Participant{}, err
	}
	for _, p := range items {
		if p.ID == participantID {
			now := e.clock.Now()
			p.Readiness = value
			p.UpdatedAt = now
			if value == domain.Present {
				p.ArrivalAt = &now
			}
			if err = e.store.PutParticipant(p); err != nil {
				return domain.Participant{}, err
			}
			d, _ := e.store.Drill(id)
			if err = e.record(ctx, id, "readiness", actor, "参与者状态已更新", "", string(value), d.Revision); err != nil {
				return domain.Participant{}, err
			}
			return p, nil
		}
	}
	return domain.Participant{}, domain.ErrNotFound
}
func (e *Engine) AddCheckpoint(ctx context.Context, id string, input domain.AddCheckpointInput) (domain.Checkpoint, error) {
	if err := domain.ValidateCheckpoint(input); err != nil {
		return domain.Checkpoint{}, err
	}
	d, err := e.store.Drill(id)
	if err != nil {
		return domain.Checkpoint{}, err
	}
	if d.Status == domain.Closed {
		return domain.Checkpoint{}, domain.ErrClosed
	}
	now := e.clock.Now()
	c := domain.Checkpoint{ID: e.ids.Next("checkpoint"), DrillID: id, Title: input.Title, Area: input.Area, Owner: input.Owner, Critical: input.Critical, Sequence: input.Sequence, State: domain.Pending, Evidence: input.Evidence, CreatedAt: now, UpdatedAt: now}
	if err = e.store.PutCheckpoint(c); err != nil {
		return domain.Checkpoint{}, err
	}
	d.CheckpointCount++
	d.Revision++
	d.UpdatedAt = now
	if err = e.store.Update(d, d.Revision-1); err != nil {
		return domain.Checkpoint{}, err
	}
	if err = e.record(ctx, id, "checkpoint_added", input.Owner, "检查点已登记", "", c.ID, d.Revision); err != nil {
		return domain.Checkpoint{}, err
	}
	return c, nil
}
func (e *Engine) Confirm(ctx context.Context, id, checkpointID string, input domain.ConfirmCheckpointInput) (domain.Checkpoint, error) {
	if err := domain.ValidateConfirmation(input); err != nil {
		return domain.Checkpoint{}, err
	}
	scope := domain.NewConfirmationScope(id, checkpointID)
	if !scope.Valid() {
		return domain.Checkpoint{}, domain.ErrNotFound
	}
	c, err := e.store.Checkpoint(scope.CheckpointID)
	if err != nil {
		return domain.Checkpoint{}, err
	}
	if c.DrillID != scope.DrillID {
		return domain.Checkpoint{}, domain.ErrNotFound
	}
	if c.State == domain.Confirmed {
		return domain.Checkpoint{}, domain.ErrAlreadyConfirmed
	}
	d, err := e.store.Drill(scope.DrillID)
	if err != nil {
		return domain.Checkpoint{}, err
	}
	if d.Status != domain.Running {
		return domain.Checkpoint{}, domain.ErrTransition
	}
	now := e.clock.Now()
	c.State = domain.Confirmed
	c.ConfirmedBy = input.Actor
	c.ConfirmedAt = &now
	c.Observation = input.Observation
	if input.Evidence != "" {
		c.Evidence = input.Evidence
	}
	c.UpdatedAt = now
	if err = e.store.UpdateCheckpoint(c); err != nil {
		return domain.Checkpoint{}, err
	}
	d.ConfirmedCount++
	d.Revision++
	d.UpdatedAt = now
	if err = e.store.Update(d, d.Revision-1); err != nil {
		return domain.Checkpoint{}, err
	}
	if err = e.record(ctx, scope.DrillID, "checkpoint_confirmed", input.Actor, "检查点已确认", "pending", "confirmed", d.Revision); err != nil {
		return domain.Checkpoint{}, err
	}
	return c, nil
}
