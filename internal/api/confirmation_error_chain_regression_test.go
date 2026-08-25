package api

import (
	"context"
	"errors"
	"example.com/drill-sentinel/internal/domain"
	"testing"
)

func TestDuplicateConfirmationPreservesSentinelIdentity(t *testing.T) {
	engine, drill, checkpoint := confirmedCheckpoint(t)
	_, err := engine.Confirm(context.Background(), drill.ID, checkpoint.ID, domain.ConfirmCheckpointInput{Actor: "林海"})
	if !errors.Is(err, domain.ErrAlreadyConfirmed) {
		t.Fatalf("duplicate confirmation lost sentinel identity: %v", err)
	}
}
