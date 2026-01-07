package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/themoderngeek/event-ingestor/internal/domain"
)

type fakeRepo struct {
	saveErr error
}

func (f *fakeRepo) Save(ctx context.Context, event domain.Event) error {
	return f.saveErr
}

func (f *fakeRepo) GetByID(ctx context.Context, id string) (domain.Event, error) {
	return domain.Event{}, nil
}

func TestIngestor_Ingest(t *testing.T) {
	dbErr := errors.New("database failure")

	tests := []struct {
		name    string
		event   domain.Event
		repoErr error
		wantErr bool
		errIs   error
	}{
		{
			name: "success",
			event: domain.Event{
				Source:    "valid-source",
				Payload:   map[string]interface{}{"foo": "bar"},
				CreatedAt: time.Now(),
			},
			repoErr: nil,
			wantErr: false,
		},
		{
			name: "validation error - empty source",
			event: domain.Event{
				Source: "",
			},
			repoErr: nil,
			wantErr: true,
		},
		{
			name: "repository error",
			event: domain.Event{
				Source: "valid-source",
			},
			repoErr: dbErr,
			wantErr: true,
			errIs:   dbErr,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{saveErr: tt.repoErr}
			svc := NewIngestor(repo)

			err := svc.Ingest(context.Background(), tt.event)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.errIs != nil {
					assert.ErrorIs(t, err, tt.errIs)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
