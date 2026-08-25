package store

import (
	"example.com/drill-sentinel/internal/domain"
	"time"
)

func Seed(m *Memory, now time.Time) error {
	d := domain.Drill{ID: "demo-001", Title: "园区疏散演练", Venue: "北侧集合区", Scenario: "模拟通信中断后的人员疏散", Coordinator: "林海", Status: domain.Preparing, Revision: 1, CreatedAt: now, UpdatedAt: now, Tags: []string{"疏散", "通信"}}
	if err := m.Create(d); err != nil {
		return err
	}
	p := domain.Participant{ID: "demo-participant-001", DrillID: d.ID, Name: "周岚", Role: "现场负责人", Team: "引导组", Contact: "radio-7", Readiness: domain.Present, IsLead: true, CanAcknowledge: true, CreatedAt: now, UpdatedAt: now}
	c := domain.Checkpoint{ID: "demo-checkpoint-001", DrillID: d.ID, Title: "集合区引导标识到位", Area: "北侧集合区", Owner: "周岚", Critical: true, Sequence: 1, State: domain.Pending, CreatedAt: now, UpdatedAt: now}
	n := domain.Notice{ID: "demo-notice-001", DrillID: d.ID, Author: "林海", Audience: "全体参与者", Message: "请在简报开始前确认通信设备", Severity: "info", CreatedAt: now}
	if err := m.PutParticipant(p); err != nil {
		return err
	}
	if err := m.PutCheckpoint(c); err != nil {
		return err
	}
	if err := m.PutNotice(n); err != nil {
		return err
	}
	return m.Event(domain.Event{ID: "demo-event-001", DrillID: d.ID, Kind: "created", Actor: "system", Summary: "演示演练已加载", At: now, Revision: 1, Metadata: map[string]string{"source": "seed"}})
}
