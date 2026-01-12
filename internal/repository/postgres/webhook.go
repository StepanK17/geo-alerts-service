package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/StepanK17/geo-alerts-service/internal/database"
	"github.com/StepanK17/geo-alerts-service/internal/domain"
	"github.com/StepanK17/geo-alerts-service/internal/repository"
)

type webhookRepository struct {
	txManager *database.TxManager
}

func NewWebhookRepository(txManager *database.TxManager) repository.WebhookRepository {
	return &webhookRepository{txManager: txManager}
}

func (r *webhookRepository) Create(ctx context.Context, task domain.WebhookTask) (*domain.WebhookTask, error) {
	executor := r.txManager.GetExecutor(ctx)

	query := `
		INSERT INTO webhook_tasks (location_check_id, user_id, payload, status)
		VALUES ($1, $2, $3, $4)
		RETURNING id, location_check_id, user_id, payload, status, attempts, last_attempt_at, created_at
	`

	var created domain.WebhookTask
	err := executor.QueryRow(ctx, query,
		task.LocationCheckID,
		task.UserID,
		task.Payload,
		domain.WebhookStatusPending,
	).Scan(
		&created.ID,
		&created.LocationCheckID,
		&created.UserID,
		&created.Payload,
		&created.Status,
		&created.Attempts,
		&created.LastAttemptAt,
		&created.CreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create webhook task: %w", err)
	}

	return &created, nil
}

func (r *webhookRepository) GetPending(ctx context.Context, limit int) ([]domain.WebhookTask, error) {
	executor := r.txManager.GetExecutor(ctx)

	query := `
		SELECT id, location_check_id, user_id, payload, status, attempts, last_attempt_at, created_at
		FROM webhook_tasks
		WHERE status = $1
		ORDER BY created_at ASC
		LIMIT $2
		FOR UPDATE SKIP LOCKED
	`

	rows, err := executor.Query(ctx, query, domain.WebhookStatusPending, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending webhooks: %w", err)
	}
	defer rows.Close()

	var tasks []domain.WebhookTask
	for rows.Next() {
		var task domain.WebhookTask
		err := rows.Scan(
			&task.ID,
			&task.LocationCheckID,
			&task.UserID,
			&task.Payload,
			&task.Status,
			&task.Attempts,
			&task.LastAttemptAt,
			&task.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan webhook task: %w", err)
		}
		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (r *webhookRepository) UpdateStatus(ctx context.Context, id int64, status domain.WebhookStatus, errorMsg string) error {
	executor := r.txManager.GetExecutor(ctx)

	query := `
		UPDATE webhook_tasks
		SET status = $2, error_message = $3, last_attempt_at = $4
		WHERE id = $1
	`

	_, err := executor.Exec(ctx, query, id, status, errorMsg, time.Now())
	if err != nil {
		return fmt.Errorf("failed to update webhook status: %w", err)
	}

	return nil
}

func (r *webhookRepository) IncrementAttempts(ctx context.Context, id int64) error {
	executor := r.txManager.GetExecutor(ctx)

	query := `
		UPDATE webhook_tasks
		SET attempts = attempts + 1, last_attempt_at = $2
		WHERE id = $1
	`

	_, err := executor.Exec(ctx, query, id, time.Now())
	if err != nil {
		return fmt.Errorf("failed to increment attempts: %w", err)
	}

	return nil
}
