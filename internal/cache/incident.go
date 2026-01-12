package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/StepanK17/geo-alerts-service/internal/domain"
)

type IncidentCache interface {
	Get(ctx context.Context, id int64) (*domain.Incident, error)
	Set(ctx context.Context, incident *domain.Incident) error
	Delete(ctx context.Context, id int64) error
	GetActive(ctx context.Context) ([]domain.Incident, error)
	SetActive(ctx context.Context, incidents []domain.Incident) error
	InvalidateActive(ctx context.Context) error
}

type incidentCache struct {
	client *redis.Client
	ttl    time.Duration
}

const (
	incidentKeyPrefix = "incident:"
	activeKey         = "incidents:active"
)

func NewIncidentCache(client *redis.Client, ttl time.Duration) IncidentCache {
	return &incidentCache{
		client: client,
		ttl:    ttl,
	}
}

func (c *incidentCache) Get(ctx context.Context, id int64) (*domain.Incident, error) {
	key := fmt.Sprintf("%s%d", incidentKeyPrefix, id)

	payload, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get incident cache: %w", err)
	}

	var incident domain.Incident
	if err := json.Unmarshal([]byte(payload), &incident); err != nil {
		return nil, fmt.Errorf("failed to decode incident cache: %w", err)
	}

	return &incident, nil
}

func (c *incidentCache) Set(ctx context.Context, incident *domain.Incident) error {
	key := fmt.Sprintf("%s%d", incidentKeyPrefix, incident.ID)

	payload, err := json.Marshal(incident)
	if err != nil {
		return fmt.Errorf("failed to encode incident cache: %w", err)
	}

	if err := c.client.Set(ctx, key, payload, c.ttl).Err(); err != nil {
		return fmt.Errorf("failed to set incident cache: %w", err)
	}

	return nil
}

func (c *incidentCache) Delete(ctx context.Context, id int64) error {
	key := fmt.Sprintf("%s%d", incidentKeyPrefix, id)

	if err := c.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete incident cache: %w", err)
	}

	return nil
}

func (c *incidentCache) GetActive(ctx context.Context) ([]domain.Incident, error) {
	payload, err := c.client.Get(ctx, activeKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get active incidents cache: %w", err)
	}

	var incidents []domain.Incident
	if err := json.Unmarshal([]byte(payload), &incidents); err != nil {
		return nil, fmt.Errorf("failed to decode active incidents cache: %w", err)
	}

	return incidents, nil
}

func (c *incidentCache) SetActive(ctx context.Context, incidents []domain.Incident) error {
	payload, err := json.Marshal(incidents)
	if err != nil {
		return fmt.Errorf("failed to encode active incidents cache: %w", err)
	}

	if err := c.client.Set(ctx, activeKey, payload, c.ttl).Err(); err != nil {
		return fmt.Errorf("failed to set active incidents cache: %w", err)
	}

	return nil
}

func (c *incidentCache) InvalidateActive(ctx context.Context) error {
	if err := c.client.Del(ctx, activeKey).Err(); err != nil {
		return fmt.Errorf("failed to invalidate active incidents cache: %w", err)
	}

	return nil
}
