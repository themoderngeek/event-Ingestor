package service

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/themoderngeek/event-ingestor/internal/domain"
)

type AsyncProcessor struct {
	repo      domain.EventRepository
	eventChan chan domain.Event
	wg        sync.WaitGroup
	quit      chan struct{}
}

func NewAsyncProcessor(repo domain.EventRepository, bufferSize int) *AsyncProcessor {
	return &AsyncProcessor{
		repo:      repo,
		eventChan: make(chan domain.Event, bufferSize),
		quit:      make(chan struct{}),
	}
}

func (p *AsyncProcessor) Start(workers int, ratePerSecond int) {
	if ratePerSecond <= 0 {
		ratePerSecond = 1
	}
	tickInterval := time.Second / time.Duration(ratePerSecond)

	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			ticker := time.NewTicker(tickInterval)
			defer ticker.Stop()

			for {
				select {
				case <-p.quit:
					return
				case event := <-p.eventChan:
					<-ticker.C // Rate limit
					if err := p.repo.Save(context.Background(), event); err != nil {
						slog.Error("async processor failed to save event", "error", err)
					}
				}
			}
		}()
	}
}

func (p *AsyncProcessor) Ingest(ctx context.Context, event domain.Event) error {
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now()
	}

	select {
	case p.eventChan <- event:
		return nil
	default:
		return errors.New("buffer full")
	}
}

func (p *AsyncProcessor) Shutdown() {
	close(p.quit)
	p.wg.Wait()
}
