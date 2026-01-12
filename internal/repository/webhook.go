package repository

import (
	"context"

	"github.com/StepanK17/geo-alerts-service/internal/domain"
)

type WebhookRepository interface {
	Create(ctx context.Context, task domain.WebhookTask) (*domain.WebhookTask, error)
	GetPending(ctx context.Context, limit int) ([]domain.WebhookTask, error)
	UpdateStatus(ctx context.Context, id int64, status domain.WebhookStatus, errorMsg string) error
	IncrementAttempts(ctx context.Context, id int64) error
}
