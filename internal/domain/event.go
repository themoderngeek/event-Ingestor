package domain

import (
	"context"
	"time"
)

type Event struct {
	ID        string                 `json:"id"`
	Source    string                 `json:"source"`
	Payload   map[string]interface{} `json:"payload"`
	CreatedAt time.Time              `json:"created_at"`
}

type EventRepository interface {
	Save(ctx context.Context, event Event) error
	GetByID(ctx context.Context, id string) (Event, error)
}
