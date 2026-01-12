package repository

import (
	"context"

	"github.com/StepanK17/geo-alerts-service/internal/domain"
)

type IncidentRepository interface {
	Create(ctx context.Context, input domain.CreateIncidentInput) (*domain.Incident, error)
	GetByID(ctx context.Context, id int64) (*domain.Incident, error)
	GetAll(ctx context.Context, filter domain.IncidentFilter) ([]domain.Incident, error)
	Update(ctx context.Context, id int64, input domain.UpdateIncidentInput) (*domain.Incident, error)
	Deactivate(ctx context.Context, id int64) error
	GetActiveInRadius(ctx context.Context, lat, lon, radiusKm float64) ([]domain.Incident, error)
	Count(ctx context.Context, filter domain.IncidentFilter) (int, error)
}
