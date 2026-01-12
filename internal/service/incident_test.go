package service

import (
	"context"
	"errors"
	"testing"

	"github.com/StepanK17/geo-alerts-service/internal/cache"
	"github.com/StepanK17/geo-alerts-service/internal/domain"
	"github.com/StepanK17/geo-alerts-service/internal/repository"
)

type fakeIncidentRepo struct {
	getByIDCalled bool
	getAllCalled  bool
	updateCalled  bool
	createCalled  bool
	countCalled   bool

	incidents []domain.Incident
	incident  *domain.Incident
	count     int
	getAllErr error
}

func (f *fakeIncidentRepo) Create(ctx context.Context, input domain.CreateIncidentInput) (*domain.Incident, error) {
	f.createCalled = true
	return f.incident, nil
}

func (f *fakeIncidentRepo) GetByID(ctx context.Context, id int64) (*domain.Incident, error) {
	f.getByIDCalled = true
	if f.incident == nil {
		return nil, domain.ErrIncidentNotFound
	}
	return f.incident, nil
}

func (f *fakeIncidentRepo) GetAll(ctx context.Context, filter domain.IncidentFilter) ([]domain.Incident, error) {
	f.getAllCalled = true
	return f.incidents, f.getAllErr
}

func (f *fakeIncidentRepo) Update(ctx context.Context, id int64, input domain.UpdateIncidentInput) (*domain.Incident, error) {
	f.updateCalled = true
	if f.incident == nil {
		return nil, domain.ErrIncidentNotFound
	}
	return f.incident, nil
}

func (f *fakeIncidentRepo) Deactivate(ctx context.Context, id int64) error {
	return nil
}

func (f *fakeIncidentRepo) GetActiveInRadius(ctx context.Context, lat, lon, radiusKm float64) ([]domain.Incident, error) {
	return nil, nil
}

func (f *fakeIncidentRepo) Count(ctx context.Context, filter domain.IncidentFilter) (int, error) {
	f.countCalled = true
	return f.count, nil
}

type fakeIncidentCache struct {
	byID          map[int64]*domain.Incident
	active        []domain.Incident
	activeSet     bool
	setCalledWith *domain.Incident
}

func (f *fakeIncidentCache) Get(ctx context.Context, id int64) (*domain.Incident, error) {
	if f.byID == nil {
		return nil, nil
	}
	return f.byID[id], nil
}

func (f *fakeIncidentCache) Set(ctx context.Context, incident *domain.Incident) error {
	f.setCalledWith = incident
	return nil
}

func (f *fakeIncidentCache) Delete(ctx context.Context, id int64) error {
	return nil
}

func (f *fakeIncidentCache) GetActive(ctx context.Context) ([]domain.Incident, error) {
	if f.active == nil {
		return nil, nil
	}
	return f.active, nil
}

func (f *fakeIncidentCache) SetActive(ctx context.Context, incidents []domain.Incident) error {
	f.activeSet = true
	f.active = incidents
	return nil
}

func (f *fakeIncidentCache) InvalidateActive(ctx context.Context) error {
	return nil
}

var _ repository.IncidentRepository = (*fakeIncidentRepo)(nil)
var _ cache.IncidentCache = (*fakeIncidentCache)(nil)

func TestIncidentService_Create_InvalidInput(t *testing.T) {
	repo := &fakeIncidentRepo{}
	cache := &fakeIncidentCache{}
	svc := NewIncidentService(repo, cache)

	_, err := svc.Create(context.Background(), domain.CreateIncidentInput{
		Title:     "test",
		Latitude:  0,
		Longitude: 0,
		Radius:    -1,
	})
	if !errors.Is(err, domain.ErrInvalidRadius) {
		t.Fatalf("expected ErrInvalidRadius, got %v", err)
	}
	if repo.createCalled {
		t.Fatalf("repo.Create should not be called on invalid input")
	}
}

func TestIncidentService_Update_InvalidLatitude(t *testing.T) {
	repo := &fakeIncidentRepo{incident: &domain.Incident{ID: 1}}
	cache := &fakeIncidentCache{}
	svc := NewIncidentService(repo, cache)

	lat := 100.0
	_, err := svc.Update(context.Background(), 1, domain.UpdateIncidentInput{
		Latitude: &lat,
	})
	if !errors.Is(err, domain.ErrInvalidCoordinates) {
		t.Fatalf("expected ErrInvalidCoordinates, got %v", err)
	}
	if repo.updateCalled {
		t.Fatalf("repo.Update should not be called on invalid input")
	}
}

func TestIncidentService_GetByID_UsesCache(t *testing.T) {
	repo := &fakeIncidentRepo{}
	cache := &fakeIncidentCache{
		byID: map[int64]*domain.Incident{
			1: {ID: 1, Title: "cached"},
		},
	}
	svc := NewIncidentService(repo, cache)

	incident, err := svc.GetByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if incident == nil || incident.Title != "cached" {
		t.Fatalf("expected cached incident, got %+v", incident)
	}
	if repo.getByIDCalled {
		t.Fatalf("repo.GetByID should not be called when cache hit")
	}
}

func TestIncidentService_GetByID_FallsBackToRepo(t *testing.T) {
	repo := &fakeIncidentRepo{incident: &domain.Incident{ID: 2, Title: "db"}}
	cache := &fakeIncidentCache{}
	svc := NewIncidentService(repo, cache)

	incident, err := svc.GetByID(context.Background(), 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if incident == nil || incident.Title != "db" {
		t.Fatalf("expected repo incident, got %+v", incident)
	}
	if !repo.getByIDCalled {
		t.Fatalf("repo.GetByID should be called when cache miss")
	}
	if cache.setCalledWith == nil || cache.setCalledWith.ID != 2 {
		t.Fatalf("expected cache.Set to be called with incident")
	}
}
