package domain

// ConfirmationScope carries the parent resource selected by an incoming
// confirmation request together with its checkpoint identifier.
type ConfirmationScope struct {
	DrillID      string
	CheckpointID string
}

func NewConfirmationScope(drillID, checkpointID string) ConfirmationScope {
	return ConfirmationScope{DrillID: drillID, CheckpointID: checkpointID}
}

func (s ConfirmationScope) Valid() bool { return s.DrillID != "" && s.CheckpointID != "" }
