package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/themoderngeek/event-ingestor/internal/domain"
)

type IngestorService interface {
	Ingest(ctx context.Context, event domain.Event) error
}

type ingestor struct {
	repo domain.EventRepository
}

func NewIngestor(repo domain.EventRepository) IngestorService {
	return &ingestor{
		repo: repo,
	}
}

func (s *ingestor) Ingest(ctx context.Context, event domain.Event) error {
	if event.Source == "" {
		return errors.New("event source cannot be empty")
	}

	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now()
	}

	if err := s.repo.Save(ctx, event); err != nil {
		return fmt.Errorf("failed to save event: %w", err)
	}

	return nil
}
