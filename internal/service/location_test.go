package service

import (
	"context"
	"testing"

	"github.com/StepanK17/geo-alerts-service/internal/cache"
	"github.com/StepanK17/geo-alerts-service/internal/domain"
	"github.com/StepanK17/geo-alerts-service/internal/repository"
)

type fakeLocationIncidentRepo struct {
	getAllCalled bool
	incidents    []domain.Incident
}

func (f *fakeLocationIncidentRepo) Create(ctx context.Context, input domain.CreateIncidentInput) (*domain.Incident, error) {
	return nil, nil
}

func (f *fakeLocationIncidentRepo) GetByID(ctx context.Context, id int64) (*domain.Incident, error) {
	return nil, nil
}

func (f *fakeLocationIncidentRepo) GetAll(ctx context.Context, filter domain.IncidentFilter) ([]domain.Incident, error) {
	f.getAllCalled = true
	return f.incidents, nil
}

func (f *fakeLocationIncidentRepo) Update(ctx context.Context, id int64, input domain.UpdateIncidentInput) (*domain.Incident, error) {
	return nil, nil
}

func (f *fakeLocationIncidentRepo) Deactivate(ctx context.Context, id int64) error {
	return nil
}

func (f *fakeLocationIncidentRepo) GetActiveInRadius(ctx context.Context, lat, lon, radiusKm float64) ([]domain.Incident, error) {
	return nil, nil
}

func (f *fakeLocationIncidentRepo) Count(ctx context.Context, filter domain.IncidentFilter) (int, error) {
	return 0, nil
}

type fakeLocationCache struct {
	active    []domain.Incident
	setActive bool
}

func (f *fakeLocationCache) Get(ctx context.Context, id int64) (*domain.Incident, error) {
	return nil, nil
}

func (f *fakeLocationCache) Set(ctx context.Context, incident *domain.Incident) error {
	return nil
}

func (f *fakeLocationCache) Delete(ctx context.Context, id int64) error {
	return nil
}

func (f *fakeLocationCache) GetActive(ctx context.Context) ([]domain.Incident, error) {
	if f.active == nil {
		return nil, nil
	}
	return f.active, nil
}

func (f *fakeLocationCache) SetActive(ctx context.Context, incidents []domain.Incident) error {
	f.setActive = true
	f.active = incidents
	return nil
}

func (f *fakeLocationCache) InvalidateActive(ctx context.Context) error {
	return nil
}

var _ repository.IncidentRepository = (*fakeLocationIncidentRepo)(nil)
var _ cache.IncidentCache = (*fakeLocationCache)(nil)

func TestLocationService_CheckLocation_UsesCache(t *testing.T) {
	repo := &fakeLocationIncidentRepo{
		incidents: []domain.Incident{
			{ID: 1, Latitude: 10, Longitude: 10, Radius: 100},
		},
	}
	cache := &fakeLocationCache{
		active: []domain.Incident{
			{ID: 1, Latitude: 10, Longitude: 10, Radius: 100},
		},
	}

	svc := NewLocationService(repo, nil, nil, cache, nil, nil)

	result, _, err := svc.CheckLocation(context.Background(), domain.CheckLocationInput{
		UserID:    "u1",
		Latitude:  10,
		Longitude: 10,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.InDanger || len(result.Incidents) != 1 {
		t.Fatalf("expected incident match, got %+v", result)
	}
	if repo.getAllCalled {
		t.Fatalf("repo.GetAll should not be called when cache hit")
	}
}

func TestLocationService_CheckLocation_FetchesFromRepo(t *testing.T) {
	repo := &fakeLocationIncidentRepo{
		incidents: []domain.Incident{
			{ID: 2, Latitude: 20, Longitude: 20, Radius: 100},
		},
	}
	cache := &fakeLocationCache{}

	svc := NewLocationService(repo, nil, nil, cache, nil, nil)

	result, _, err := svc.CheckLocation(context.Background(), domain.CheckLocationInput{
		UserID:    "u2",
		Latitude:  20,
		Longitude: 20,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.InDanger || len(result.Incidents) != 1 {
		t.Fatalf("expected incident match, got %+v", result)
	}
	if !repo.getAllCalled {
		t.Fatalf("repo.GetAll should be called on cache miss")
	}
	if !cache.setActive {
		t.Fatalf("cache.SetActive should be called after DB fetch")
	}
}
