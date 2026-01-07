package memory

import (
	"context"
	"errors"
	"sync"

	"github.com/themoderngeek/event-ingestor/internal/domain"
)

type EventRepo struct {
	mu     sync.RWMutex
	events map[string]domain.Event
}

func NewEventRepo() *EventRepo {
	return &EventRepo{
		events: make(map[string]domain.Event),
	}
}

func (r *EventRepo) Save(ctx context.Context, event domain.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.events[event.ID] = event
	return nil
}

func (r *EventRepo) GetByID(ctx context.Context, id string) (domain.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	event, exists := r.events[id]
	if !exists {
		return domain.Event{}, errors.New("event not found")
	}

	return event, nil
}
