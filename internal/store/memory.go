package store

import (
	"example.com/drill-sentinel/internal/domain"
	"sort"
	"sync"
)

type Memory struct {
	mu           sync.RWMutex
	drills       map[string]domain.Drill
	participants map[string]domain.Participant
	checkpoints  map[string]domain.Checkpoint
	notices      map[string]domain.Notice
	events       map[string][]domain.Event
	latestEvents domain.EventView
}

func New() *Memory {
	return &Memory{drills: map[string]domain.Drill{}, participants: map[string]domain.Participant{}, checkpoints: map[string]domain.Checkpoint{}, notices: map[string]domain.Notice{}, events: map[string][]domain.Event{}}
}
func (m *Memory) Create(v domain.Drill) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.drills[v.ID] = v
	return nil
}
func (m *Memory) Drill(id string) (domain.Drill, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.drills[id]
	if !ok {
		return domain.Drill{}, domain.ErrNotFound
	}
	v.Tags = append([]string(nil), v.Tags...)
	return v, nil
}
func (m *Memory) Update(v domain.Drill, expected int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	old, ok := m.drills[v.ID]
	if !ok {
		return domain.ErrNotFound
	}
	if err := domain.RequireRevision(expected, old.Revision); err != nil {
		return err
	}
	m.drills[v.ID] = v
	return nil
}
func (m *Memory) List() []domain.Drill {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]domain.Drill, 0, len(m.drills))
	for _, v := range m.drills {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out
}
func (m *Memory) PutParticipant(v domain.Participant) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.participants[v.ID] = v
	return nil
}
func (m *Memory) PutCheckpoint(v domain.Checkpoint) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.checkpoints[v.ID] = v
	return nil
}
func (m *Memory) PutNotice(v domain.Notice) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.notices[v.ID] = v
	return nil
}
func (m *Memory) Checkpoint(id string) (domain.Checkpoint, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.checkpoints[id]
	if !ok {
		return domain.Checkpoint{}, domain.ErrNotFound
	}
	return v, nil
}
func (m *Memory) UpdateCheckpoint(v domain.Checkpoint) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.checkpoints[v.ID]; !ok {
		return domain.ErrNotFound
	}
	m.checkpoints[v.ID] = v
	return nil
}
func (m *Memory) Event(v domain.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events[v.DrillID] = append(m.events[v.DrillID], v)
	return nil
}
func (m *Memory) Snapshot(id string) (domain.Snapshot, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	d, ok := m.drills[id]
	if !ok {
		return domain.Snapshot{}, domain.ErrNotFound
	}
	p := []domain.Participant{}
	c := []domain.Checkpoint{}
	n := []domain.Notice{}
	for _, v := range m.participants {
		if v.DrillID == id {
			p = append(p, v)
		}
	}
	for _, v := range m.checkpoints {
		if v.DrillID == id {
			c = append(c, v)
		}
	}
	for _, v := range m.notices {
		if v.DrillID == id {
			n = append(n, v)
		}
	}
	sort.Slice(p, func(i, j int) bool { return p[i].Name < p[j].Name })
	sort.Slice(c, func(i, j int) bool { return c[i].Sequence < c[j].Sequence })
	sort.Slice(n, func(i, j int) bool { return n[i].CreatedAt.Before(n[j].CreatedAt) })
	return domain.Snapshot{Drill: d, Participants: p, Checkpoints: c, Notices: n, Events: append([]domain.Event(nil), m.events[id]...), Completion: domain.CompletionFor(c)}, nil
}
func (m *Memory) Participants(id string) ([]domain.Participant, error) {
	s, err := m.Snapshot(id)
	return s.Participants, err
}
func (m *Memory) Checkpoints(id string) ([]domain.Checkpoint, error) {
	s, err := m.Snapshot(id)
	return s.Checkpoints, err
}
func (m *Memory) Notices(id string) ([]domain.Notice, error) {
	s, err := m.Snapshot(id)
	return s.Notices, err
}
func (m *Memory) Events(id string) ([]domain.Event, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.drills[id]; !ok {
		return nil, domain.ErrNotFound
	}
	if m.latestEvents.HasEvents() {
		return m.latestEvents.CloneEvents(), nil
	}
	m.latestEvents = domain.NewEventView(id, m.events[id])
	return m.latestEvents.CloneEvents(), nil
}
