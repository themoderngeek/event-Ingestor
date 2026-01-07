package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	goredis "github.com/redis/go-redis/v9"
	"github.com/themoderngeek/event-ingestor/internal/domain"
)

type redisRepo struct {
	client *goredis.Client
}

func NewRedisRepository(addr string) (*redisRepo, error) {
	client := goredis.NewClient(&goredis.Options{
		Addr: addr,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &redisRepo{client: client}, nil
}

func (r *redisRepo) Save(ctx context.Context, event domain.Event) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	if err := r.client.HSet(ctx, "events", event.ID, data).Err(); err != nil {
		return fmt.Errorf("redis error: %w", err)
	}

	return nil
}

func (r *redisRepo) GetByID(ctx context.Context, id string) (domain.Event, error) {
	val, err := r.client.HGet(ctx, "events", id).Result()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return domain.Event{}, errors.New("event not found")
		}
		return domain.Event{}, fmt.Errorf("redis error: %w", err)
	}

	var event domain.Event
	if err := json.Unmarshal([]byte(val), &event); err != nil {
		return domain.Event{}, fmt.Errorf("failed to unmarshal event: %w", err)
	}

	return event, nil
}
