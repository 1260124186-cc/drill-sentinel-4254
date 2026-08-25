package domain

import "time"

// ApplyTransitionWindow maintains the timestamps displayed for a lifecycle
// transition before the drill is persisted. The original launch time is
// retained across pause, resume, and close so that the coordination desk can
// always confirm when the drill first began; only the first transition into
// Running records the start time, and only the transition into Closed records
// the close time.
func ApplyTransitionWindow(drill *Drill, next Status, at time.Time) {
	if next == Running && drill.StartedAt == nil {
		drill.StartedAt = &at
	}
	if next == Closed && drill.ClosedAt == nil {
		drill.ClosedAt = &at
	}
}

// NormalizeLifecycleWindow applies the same representation to a stored drill
// returned from a read model. The start time is preserved for every state
// (paused, running, and closed) so that snapshots taken while a drill is
// paused or after it has ended still report the original launch time.
func NormalizeLifecycleWindow(drill Drill) Drill {
	return drill
}
