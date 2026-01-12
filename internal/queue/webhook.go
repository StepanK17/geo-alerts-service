package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/StepanK17/geo-alerts-service/internal/domain"
)

const (
	webhookQueueKey   = "queue:webhooks"
	processingSetKey  = "queue:webhooks:processing"
	defaultVisibility = 30 * time.Second
)

type WebhookQueue interface {
	Push(ctx context.Context, task domain.WebhookTask) error
	Pop(ctx context.Context) (*domain.WebhookTask, error)
	Complete(ctx context.Context, taskID int64) error
	Retry(ctx context.Context, task domain.WebhookTask, delay time.Duration) error
	Len(ctx context.Context) (int64, error)
}

type webhookQueue struct {
	client     *redis.Client
	visibility time.Duration
}

func NewWebhookQueue(client *redis.Client, visibility time.Duration) WebhookQueue {
	if visibility == 0 {
		visibility = defaultVisibility
	}
	return &webhookQueue{
		client:     client,
		visibility: visibility,
	}
}

func (q *webhookQueue) Push(ctx context.Context, task domain.WebhookTask) error {
	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	score := float64(time.Now().Unix())
	member := redis.Z{
		Score:  score,
		Member: data,
	}

	if err := q.client.ZAdd(ctx, webhookQueueKey, member).Err(); err != nil {
		return fmt.Errorf("failed to push task to queue: %w", err)
	}

	return nil
}

func (q *webhookQueue) Pop(ctx context.Context) (*domain.WebhookTask, error) {
	now := float64(time.Now().Unix())

	script := redis.NewScript(`
		local items = redis.call('ZRANGEBYSCORE', KEYS[1], '-inf', ARGV[1], 'LIMIT', 0, 1)
		if #items == 0 then
			return nil
		end
		redis.call('ZREM', KEYS[1], items[1])
		redis.call('ZADD', KEYS[2], ARGV[2], items[1])
		return items[1]
	`)

	processingScore := float64(time.Now().Add(q.visibility).Unix())

	result, err := script.Run(ctx, q.client, []string{webhookQueueKey, processingSetKey}, now, processingScore).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to pop task from queue: %w", err)
	}

	data, ok := result.(string)
	if !ok {
		return nil, fmt.Errorf("unexpected result type: %T", result)
	}

	var task domain.WebhookTask
	if err := json.Unmarshal([]byte(data), &task); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task: %w", err)
	}

	return &task, nil
}

func (q *webhookQueue) Complete(ctx context.Context, taskID int64) error {

	members, err := q.client.ZRange(ctx, processingSetKey, 0, -1).Result()
	if err != nil {
		return fmt.Errorf("failed to get processing tasks: %w", err)
	}

	for _, member := range members {
		var task domain.WebhookTask
		if err := json.Unmarshal([]byte(member), &task); err != nil {
			continue
		}
		if task.ID == taskID {
			if err := q.client.ZRem(ctx, processingSetKey, member).Err(); err != nil {
				return fmt.Errorf("failed to remove task from processing: %w", err)
			}
			break
		}
	}

	return nil
}

func (q *webhookQueue) Retry(ctx context.Context, task domain.WebhookTask, delay time.Duration) error {

	if err := q.Complete(ctx, task.ID); err != nil {
		return err
	}

	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("failed to marshal task: %w", err)
	}

	score := float64(time.Now().Add(delay).Unix())
	member := redis.Z{
		Score:  score,
		Member: data,
	}

	if err := q.client.ZAdd(ctx, webhookQueueKey, member).Err(); err != nil {
		return fmt.Errorf("failed to retry task: %w", err)
	}

	return nil
}

func (q *webhookQueue) Len(ctx context.Context) (int64, error) {
	count, err := q.client.ZCard(ctx, webhookQueueKey).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to get queue length: %w", err)
	}
	return count, nil
}
