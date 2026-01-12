package health

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type Checker struct {
	postgres *pgxpool.Pool
	redis    *redis.Client
}

func NewChecker(postgres *pgxpool.Pool, redis *redis.Client) *Checker {
	return &Checker{
		postgres: postgres,
		redis:    redis,
	}
}

func (c *Checker) CheckPostgres(ctx context.Context) error {
	if err := c.postgres.Ping(ctx); err != nil {
		return fmt.Errorf("postgres ping failed: %w", err)
	}
	return nil
}

func (c *Checker) CheckRedis(ctx context.Context) error {
	if err := c.redis.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis ping failed: %w", err)
	}
	return nil
}
