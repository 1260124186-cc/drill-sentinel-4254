package domain

// ClosureCheckpoints builds the checkpoint view used by closing and status
// responses. It copies the input so caller-owned state is never changed.
//
// Evidence captured on a checkpoint is auxiliary information only; it must not
// substitute for the formal confirmation performed by the responsible owner.
// Only checkpoints whose State was advanced to Confirmed through the
// confirmation flow are treated as complete, so closing and snapshot views
// stay consistent and unconfirmed critical items keep surfacing as blockers.
func ClosureCheckpoints(items []Checkpoint) []Checkpoint {
	out := append([]Checkpoint(nil), items...)
	return out
}
