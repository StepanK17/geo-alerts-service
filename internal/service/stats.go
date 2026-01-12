package service

import (
	"context"

	"github.com/StepanK17/geo-alerts-service/internal/domain"
	"github.com/StepanK17/geo-alerts-service/internal/repository"
)

type StatsService interface {
	GetIncidentStats(ctx context.Context) ([]domain.IncidentStats, error)
}

type statsService struct {
	locationCheckRepo repository.LocationCheckRepository
	timeWindowMinutes int
}

func NewStatsService(
	locationCheckRepo repository.LocationCheckRepository,
	timeWindowMinutes int,
) StatsService {
	return &statsService{
		locationCheckRepo: locationCheckRepo,
		timeWindowMinutes: timeWindowMinutes,
	}
}

func (s *statsService) GetIncidentStats(ctx context.Context) ([]domain.IncidentStats, error) {
	return s.locationCheckRepo.GetStats(ctx, s.timeWindowMinutes)
}
