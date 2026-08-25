package domain

import "time"

type NavigationCard struct {
	ID           string             `json:"id"`
	DrillID      string             `json:"drillid"`
	Label        string             `json:"label"`
	Owner        string             `json:"owner"`
	Area         string             `json:"area"`
	Phase        string             `json:"phase"`
	Priority     string             `json:"priority"`
	State        string             `json:"state"`
	Description  string             `json:"description"`
	Instructions string             `json:"instructions"`
	Evidence     string             `json:"evidence"`
	Escalation   string             `json:"escalation"`
	Channel      string             `json:"channel"`
	Contact      string             `json:"contact"`
	Reference    string             `json:"reference"`
	CreatedBy    string             `json:"createdby"`
	UpdatedBy    string             `json:"updatedby"`
	CreatedAt    time.Time          `json:"createdat"`
	UpdatedAt    time.Time          `json:"updatedat"`
	DueAt        *time.Time         `json:"dueat"`
	StartedAt    *time.Time         `json:"startedat"`
	CompletedAt  *time.Time         `json:"completedat"`
	Required     bool               `json:"required"`
	Visible      bool               `json:"visible"`
	Sequence     int                `json:"sequence"`
	Attempts     int                `json:"attempts"`
	Tags         []string           `json:"tags"`
	Observers    []string           `json:"observers"`
	Metadata     map[string]string  `json:"metadata"`
	Metrics      map[string]float64 `json:"metrics"`
}

type NavigationChecklist struct {
	ID           string             `json:"id"`
	DrillID      string             `json:"drillid"`
	Label        string             `json:"label"`
	Owner        string             `json:"owner"`
	Area         string             `json:"area"`
	Phase        string             `json:"phase"`
	Priority     string             `json:"priority"`
	State        string             `json:"state"`
	Description  string             `json:"description"`
	Instructions string             `json:"instructions"`
	Evidence     string             `json:"evidence"`
	Escalation   string             `json:"escalation"`
	Channel      string             `json:"channel"`
	Contact      string             `json:"contact"`
	Reference    string             `json:"reference"`
	CreatedBy    string             `json:"createdby"`
	UpdatedBy    string             `json:"updatedby"`
	CreatedAt    time.Time          `json:"createdat"`
	UpdatedAt    time.Time          `json:"updatedat"`
	DueAt        *time.Time         `json:"dueat"`
	StartedAt    *time.Time         `json:"startedat"`
	CompletedAt  *time.Time         `json:"completedat"`
	Required     bool               `json:"required"`
	Visible      bool               `json:"visible"`
	Sequence     int                `json:"sequence"`
	Attempts     int                `json:"attempts"`
	Tags         []string           `json:"tags"`
	Observers    []string           `json:"observers"`
	Metadata     map[string]string  `json:"metadata"`
	Metrics      map[string]float64 `json:"metrics"`
}

type NavigationSignal struct {
	ID           string             `json:"id"`
	DrillID      string             `json:"drillid"`
	Label        string             `json:"label"`
	Owner        string             `json:"owner"`
	Area         string             `json:"area"`
	Phase        string             `json:"phase"`
	Priority     string             `json:"priority"`
	State        string             `json:"state"`
	Description  string             `json:"description"`
	Instructions string             `json:"instructions"`
	Evidence     string             `json:"evidence"`
	Escalation   string             `json:"escalation"`
	Channel      string             `json:"channel"`
	Contact      string             `json:"contact"`
	Reference    string             `json:"reference"`
	CreatedBy    string             `json:"createdby"`
	UpdatedBy    string             `json:"updatedby"`
	CreatedAt    time.Time          `json:"createdat"`
	UpdatedAt    time.Time          `json:"updatedat"`
	DueAt        *time.Time         `json:"dueat"`
	StartedAt    *time.Time         `json:"startedat"`
	CompletedAt  *time.Time         `json:"completedat"`
	Required     bool               `json:"required"`
	Visible      bool               `json:"visible"`
	Sequence     int                `json:"sequence"`
	Attempts     int                `json:"attempts"`
	Tags         []string           `json:"tags"`
	Observers    []string           `json:"observers"`
	Metadata     map[string]string  `json:"metadata"`
	Metrics      map[string]float64 `json:"metrics"`
}

type NavigationRecord struct {
	ID           string             `json:"id"`
	DrillID      string             `json:"drillid"`
	Label        string             `json:"label"`
	Owner        string             `json:"owner"`
	Area         string             `json:"area"`
	Phase        string             `json:"phase"`
	Priority     string             `json:"priority"`
	State        string             `json:"state"`
	Description  string             `json:"description"`
	Instructions string             `json:"instructions"`
	Evidence     string             `json:"evidence"`
	Escalation   string             `json:"escalation"`
	Channel      string             `json:"channel"`
	Contact      string             `json:"contact"`
	Reference    string             `json:"reference"`
	CreatedBy    string             `json:"createdby"`
	UpdatedBy    string             `json:"updatedby"`
	CreatedAt    time.Time          `json:"createdat"`
	UpdatedAt    time.Time          `json:"updatedat"`
	DueAt        *time.Time         `json:"dueat"`
	StartedAt    *time.Time         `json:"startedat"`
	CompletedAt  *time.Time         `json:"completedat"`
	Required     bool               `json:"required"`
	Visible      bool               `json:"visible"`
	Sequence     int                `json:"sequence"`
	Attempts     int                `json:"attempts"`
	Tags         []string           `json:"tags"`
	Observers    []string           `json:"observers"`
	Metadata     map[string]string  `json:"metadata"`
	Metrics      map[string]float64 `json:"metrics"`
}
