package service

import (
	"context"
	"testing"

	"github.com/StepanK17/geo-alerts-service/internal/domain"
	"github.com/StepanK17/geo-alerts-service/internal/repository"
)

type fakeLocationCheckRepo struct {
	minutes int
	stats   []domain.IncidentStats
}

func (f *fakeLocationCheckRepo) Create(ctx context.Context, input domain.CheckLocationInput) (*domain.LocationCheck, error) {
	return nil, nil
}

func (f *fakeLocationCheckRepo) SaveIncidentMatches(ctx context.Context, checkID int64, incidents []domain.IncidentWithDistance) error {
	return nil
}

func (f *fakeLocationCheckRepo) GetStats(ctx context.Context, minutes int) ([]domain.IncidentStats, error) {
	f.minutes = minutes
	return f.stats, nil
}

var _ repository.LocationCheckRepository = (*fakeLocationCheckRepo)(nil)

func TestStatsService_PassesWindow(t *testing.T) {
	repo := &fakeLocationCheckRepo{
		stats: []domain.IncidentStats{
			{IncidentID: 1, UserCount: 3},
		},
	}
	svc := NewStatsService(repo, 15)

	stats, err := svc.GetIncidentStats(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.minutes != 15 {
		t.Fatalf("expected minutes=15, got %d", repo.minutes)
	}
	if len(stats) != 1 || stats[0].IncidentID != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}
