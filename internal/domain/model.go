package domain

import "time"

type Status string

const (
	Preparing Status = "preparing"
	Running   Status = "running"
	Paused    Status = "paused"
	Closed    Status = "closed"
)

type Readiness string

const (
	Unknown Readiness = "unknown"
	Present Readiness = "present"
	Delayed Readiness = "delayed"
)

type CheckpointState string

const (
	Pending   CheckpointState = "pending"
	Confirmed CheckpointState = "confirmed"
	Blocked   CheckpointState = "blocked"
)

type Drill struct {
	ID               string     `json:"id"`
	Title            string     `json:"title"`
	Venue            string     `json:"venue"`
	Scenario         string     `json:"scenario"`
	Coordinator      string     `json:"coordinator"`
	Status           Status     `json:"status"`
	Revision         int        `json:"revision"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	StartedAt        *time.Time `json:"started_at,omitempty"`
	ClosedAt         *time.Time `json:"closed_at,omitempty"`
	ParticipantCount int        `json:"participant_count"`
	CheckpointCount  int        `json:"checkpoint_count"`
	ConfirmedCount   int        `json:"confirmed_count"`
	Tags             []string   `json:"tags"`
	Notes            string     `json:"notes"`
}
type Participant struct {
	ID             string     `json:"id"`
	DrillID        string     `json:"drill_id"`
	Name           string     `json:"name"`
	Role           string     `json:"role"`
	Team           string     `json:"team"`
	Contact        string     `json:"contact"`
	Readiness      Readiness  `json:"readiness"`
	IsLead         bool       `json:"is_lead"`
	CanAcknowledge bool       `json:"can_acknowledge"`
	ArrivalAt      *time.Time `json:"arrival_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
type Checkpoint struct {
	ID          string          `json:"id"`
	DrillID     string          `json:"drill_id"`
	Title       string          `json:"title"`
	Area        string          `json:"area"`
	Owner       string          `json:"owner"`
	Critical    bool            `json:"critical"`
	Sequence    int             `json:"sequence"`
	State       CheckpointState `json:"state"`
	Observation string          `json:"observation"`
	Evidence    string          `json:"evidence"`
	ConfirmedBy string          `json:"confirmed_by"`
	ConfirmedAt *time.Time      `json:"confirmed_at,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}
type Notice struct {
	ID        string    `json:"id"`
	DrillID   string    `json:"drill_id"`
	Author    string    `json:"author"`
	Audience  string    `json:"audience"`
	Message   string    `json:"message"`
	Severity  string    `json:"severity"`
	CreatedAt time.Time `json:"created_at"`
}
type Event struct {
	ID       string            `json:"id"`
	DrillID  string            `json:"drill_id"`
	Kind     string            `json:"kind"`
	Actor    string            `json:"actor"`
	Summary  string            `json:"summary"`
	Previous string            `json:"previous"`
	Current  string            `json:"current"`
	At       time.Time         `json:"at"`
	Revision int               `json:"revision"`
	Metadata map[string]string `json:"metadata"`
}
type Snapshot struct {
	Drill        Drill         `json:"drill"`
	Participants []Participant `json:"participants"`
	Checkpoints  []Checkpoint  `json:"checkpoints"`
	Notices      []Notice      `json:"notices"`
	Events       []Event       `json:"events"`
	Completion   Completion    `json:"completion"`
}
type Completion struct {
	Total           int     `json:"total"`
	Confirmed       int     `json:"confirmed"`
	Pending         int     `json:"pending"`
	Blocked         int     `json:"blocked"`
	CriticalPending int     `json:"critical_pending"`
	Ratio           float64 `json:"ratio"`
}
type CreateDrillInput struct {
	Title       string   `json:"title"`
	Venue       string   `json:"venue"`
	Scenario    string   `json:"scenario"`
	Coordinator string   `json:"coordinator"`
	Tags        []string `json:"tags"`
	Notes       string   `json:"notes"`
}
type AddParticipantInput struct {
	Name           string `json:"name"`
	Role           string `json:"role"`
	Team           string `json:"team"`
	Contact        string `json:"contact"`
	IsLead         bool   `json:"is_lead"`
	CanAcknowledge bool   `json:"can_acknowledge"`
}
type AddCheckpointInput struct {
	Title    string `json:"title"`
	Area     string `json:"area"`
	Owner    string `json:"owner"`
	Critical bool   `json:"critical"`
	Sequence int    `json:"sequence"`
	Evidence string `json:"evidence"`
}
type ConfirmCheckpointInput struct {
	Actor       string `json:"actor"`
	Observation string `json:"observation"`
	Evidence    string `json:"evidence"`
}
type PublishNoticeInput struct {
	Author   string `json:"author"`
	Audience string `json:"audience"`
	Message  string `json:"message"`
	Severity string `json:"severity"`
}
