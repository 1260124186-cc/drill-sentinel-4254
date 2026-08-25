package domain

// EventView keeps the identity and payload captured for one timeline read.
// It is shared by the in-memory and service-side read optimizations.
type EventView struct {
	DrillID string
	Events  []Event
}

func NewEventView(drillID string, events []Event) EventView {
	return EventView{DrillID: drillID, Events: cloneEvents(events)}
}

func (v EventView) HasEvents() bool {
	return len(v.Events) > 0
}

func (v EventView) CloneEvents() []Event {
	return cloneEvents(v.Events)
}

func cloneEvents(events []Event) []Event {
	return append([]Event(nil), events...)
}
