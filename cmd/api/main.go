package main

import (
	"context"
	"log/slog"
	stdhttp "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	httpAdapter "github.com/themoderngeek/event-ingestor/internal/adapter/http"
	"github.com/themoderngeek/event-ingestor/internal/adapter/memory"
	"github.com/themoderngeek/event-ingestor/internal/adapter/redis"
	"github.com/themoderngeek/event-ingestor/internal/domain"
	"github.com/themoderngeek/event-ingestor/internal/service"
)

func main() {
	// Initialize Logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Dependency Injection
	var repo domain.EventRepository
	var err error

	if os.Getenv("STORAGE_TYPE") == "redis" {
		addr := os.Getenv("REDIS_ADDR")
		if addr == "" {
			addr = "localhost:6379"
		}
		repo, err = redis.NewRedisRepository(addr)
		if err != nil {
			slog.Error("failed to initialize redis repository", "error", err)
			os.Exit(1)
		}
		slog.Info("using redis storage", "addr", addr)
	} else {
		repo = memory.NewEventRepo()
		slog.Info("using memory storage")
	}

	// Use AsyncProcessor with buffer size 100
	processor := service.NewAsyncProcessor(repo, 100)
	// Start 1 worker with rate limit of 10 events/second
	processor.Start(1, 10)

	handler := httpAdapter.NewEventHandler(processor)

	// Router Setup
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/events", handler.HandleIngest)

	// Server Setup
	srv := &stdhttp.Server{
		Addr:    ":8080",
		Handler: r,
	}

	// Start Server in Goroutine
	go func() {
		slog.Info("starting server on :8080")
		if err := srv.ListenAndServe(); err != nil && err != stdhttp.ErrServerClosed {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	// Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	slog.Info("server shutting down")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server forced to shutdown", "error", err)
	}

	processor.Shutdown()

	slog.Info("Server exiting")
}
