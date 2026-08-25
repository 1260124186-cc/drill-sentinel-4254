package domain

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrNotFound         = errors.New("resource not found")
	ErrInvalidInput     = errors.New("input is invalid")
	ErrTransition       = errors.New("transition is not allowed")
	ErrReadiness        = errors.New("lead participant is not ready")
	ErrCritical         = errors.New("critical checkpoint is not complete")
	ErrClosed           = errors.New("drill is closed")
	ErrAlreadyConfirmed = errors.New("checkpoint already confirmed")
	ErrConflict         = errors.New("revision conflict")
)

type FieldError struct {
	Field  string
	Detail string
}

func (e FieldError) Error() string { return e.Field + ": " + e.Detail }
func ValidateDrill(v CreateDrillInput) error {
	if strings.TrimSpace(v.Title) == "" {
		return FieldError{"title", "is required"}
	}
	if strings.TrimSpace(v.Venue) == "" {
		return FieldError{"venue", "is required"}
	}
	if strings.TrimSpace(v.Coordinator) == "" {
		return FieldError{"coordinator", "is required"}
	}
	if len(v.Tags) > 8 {
		return FieldError{"tags", "too many labels"}
	}
	return nil
}
func ValidateParticipant(v AddParticipantInput) error {
	if strings.TrimSpace(v.Name) == "" {
		return FieldError{"name", "is required"}
	}
	if strings.TrimSpace(v.Role) == "" {
		return FieldError{"role", "is required"}
	}
	if strings.TrimSpace(v.Team) == "" {
		return FieldError{"team", "is required"}
	}
	return nil
}
func ValidateCheckpoint(v AddCheckpointInput) error {
	if strings.TrimSpace(v.Title) == "" {
		return FieldError{"title", "is required"}
	}
	if strings.TrimSpace(v.Area) == "" {
		return FieldError{"area", "is required"}
	}
	if strings.TrimSpace(v.Owner) == "" {
		return FieldError{"owner", "is required"}
	}
	if v.Sequence < 1 {
		return FieldError{"sequence", "must be positive"}
	}
	return nil
}
func ValidateConfirmation(v ConfirmCheckpointInput) error {
	if strings.TrimSpace(v.Actor) == "" {
		return FieldError{"actor", "is required"}
	}
	return nil
}
func ValidateNotice(v PublishNoticeInput) error {
	if strings.TrimSpace(v.Author) == "" || strings.TrimSpace(v.Audience) == "" || strings.TrimSpace(v.Message) == "" {
		return FieldError{"notice", "author, audience, and message are required"}
	}
	if v.Severity != "info" && v.Severity != "attention" && v.Severity != "urgent" {
		return FieldError{"severity", "is invalid"}
	}
	return nil
}
func CanTransition(a, b Status) bool {
	return (a == Preparing && b == Running) || (a == Running && b == Paused) || (a == Paused && b == Running) || (a == Running && b == Closed)
}
func RequireRevision(expected, current int) error {
	if expected != 0 && expected != current {
		return fmt.Errorf("%w: expected %d current %d", ErrConflict, expected, current)
	}
	return nil
}
func CompletionFor(items []Checkpoint) Completion {
	c := Completion{Total: len(items)}
	for _, item := range items {
		if item.State == Confirmed {
			c.Confirmed++
		} else if item.State == Blocked {
			c.Blocked++
		} else {
			c.Pending++
		}
		if item.Critical && item.State != Confirmed {
			c.CriticalPending++
		}
	}
	if c.Total > 0 {
		c.Ratio = float64(c.Confirmed) / float64(c.Total)
	}
	return c
}
func HasReadyLead(items []Participant) bool {
	for _, item := range items {
		if item.IsLead && item.Readiness == Present {
			return true
		}
	}
	return false
}
func CanClose(items []Checkpoint) bool {
	for _, item := range items {
		if item.Critical && item.State != Confirmed {
			return false
		}
	}
	return true
}
