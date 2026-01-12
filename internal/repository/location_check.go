package repository

import (
	"context"

	"github.com/StepanK17/geo-alerts-service/internal/domain"
)

type LocationCheckRepository interface {
	Create(ctx context.Context, input domain.CheckLocationInput) (*domain.LocationCheck, error)
	SaveIncidentMatches(ctx context.Context, checkID int64, incidents []domain.IncidentWithDistance) error
	GetStats(ctx context.Context, minutes int) ([]domain.IncidentStats, error)
}
