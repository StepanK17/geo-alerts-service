package queue

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type RecoveryService struct {
	client   *redis.Client
	interval time.Duration
}

func NewRecoveryService(client *redis.Client, interval time.Duration) *RecoveryService {
	if interval == 0 {
		interval = time.Minute
	}
	return &RecoveryService{
		client:   client,
		interval: interval,
	}
}

// Start запускает периодическую проверку зависших задач
func (s *RecoveryService) Start(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := s.recoverStuckTasks(ctx); err != nil {

				fmt.Printf("recovery error: %v\n", err)
			}
		}
	}
}

func (s *RecoveryService) recoverStuckTasks(ctx context.Context) error {
	now := float64(time.Now().Unix())

	script := redis.NewScript(`
		local expired = redis.call('ZRANGEBYSCORE', KEYS[2], '-inf', ARGV[1])
		for i, item in ipairs(expired) do
			redis.call('ZREM', KEYS[2], item)
			redis.call('ZADD', KEYS[1], ARGV[1], item)
		end
		return #expired
	`)

	recovered, err := script.Run(ctx, s.client, []string{webhookQueueKey, processingSetKey}, now).Int()
	if err != nil {
		return fmt.Errorf("failed to recover stuck tasks: %w", err)
	}

	if recovered > 0 {
		fmt.Printf("recovered %d stuck tasks\n", recovered)
	}

	return nil
}
