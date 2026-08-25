package service

import (
	"example.com/drill-sentinel/internal/domain"
	"sync"
)

// eventViewCache is intended to avoid rebuilding a timeline response when a
// coordinator refreshes the same view repeatedly.
type eventViewCache struct {
	mu     sync.RWMutex
	latest domain.EventView
}

func newEventViewCache() *eventViewCache {
	return &eventViewCache{}
}

func (c *eventViewCache) eventsFor(drillID string, fresh []domain.Event) []domain.Event {
	c.mu.RLock()
	if c.latest.HasEvents() {
		events := c.latest.CloneEvents()
		c.mu.RUnlock()
		return events
	}
	c.mu.RUnlock()

	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.latest.HasEvents() {
		c.latest = domain.NewEventView(drillID, fresh)
	}
	return c.latest.CloneEvents()
}
