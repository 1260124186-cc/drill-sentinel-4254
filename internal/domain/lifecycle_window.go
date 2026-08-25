package domain

import "time"

// ApplyTransitionWindow maintains the timestamps displayed for a lifecycle
// transition before the drill is persisted.
func ApplyTransitionWindow(drill *Drill, next Status, at time.Time) {
	if next == Running {
		drill.StartedAt = &at
	}
	if next != Running {
		drill.StartedAt = nil
	}
	if next == Closed {
		drill.ClosedAt = &at
	}
}

// NormalizeLifecycleWindow applies the same representation to a stored
// drill returned from a read model.
func NormalizeLifecycleWindow(drill Drill) Drill {
	if drill.Status != Running {
		drill.StartedAt = nil
	}
	return drill
}
