package memory

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/themoderngeek/event-ingestor/internal/domain"
)

func TestEventRepo_Save(t *testing.T) {
	tests := []struct {
		name    string
		event   domain.Event
		wantErr bool
	}{
		{
			name: "successfully save event",
			event: domain.Event{
				ID:        "evt-123",
				Source:    "test-source",
				Payload:   map[string]interface{}{"key": "value"},
				CreatedAt: time.Now(),
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewEventRepo()
			err := repo.Save(context.Background(), tt.event)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestEventRepo_GetByID(t *testing.T) {
	now := time.Now()
	existingEvent := domain.Event{
		ID:        "evt-existing",
		Source:    "test",
		Payload:   nil,
		CreatedAt: now,
	}

	tests := []struct {
		name      string
		seed      *domain.Event
		inputID   string
		wantEvent domain.Event
		wantErr   bool
	}{
		{
			name:      "retrieve existing event",
			seed:      &existingEvent,
			inputID:   "evt-existing",
			wantEvent: existingEvent,
			wantErr:   false,
		},
		{
			name:      "retrieve non-existent ID",
			seed:      nil,
			inputID:   "evt-missing",
			wantEvent: domain.Event{},
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := NewEventRepo()
			if tt.seed != nil {
				_ = repo.Save(context.Background(), *tt.seed)
			}

			got, err := repo.GetByID(context.Background(), tt.inputID)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantEvent, got)
			}
		})
	}
}
