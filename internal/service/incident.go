package service

import (
	"context"
	"fmt"

	"github.com/StepanK17/geo-alerts-service/internal/cache"
	"github.com/StepanK17/geo-alerts-service/internal/domain"
	"github.com/StepanK17/geo-alerts-service/internal/repository"
)

type IncidentService interface {
	Create(ctx context.Context, input domain.CreateIncidentInput) (*domain.Incident, error)
	GetByID(ctx context.Context, id int64) (*domain.Incident, error)
	GetAll(ctx context.Context, filter domain.IncidentFilter) (*IncidentListResult, error)
	Update(ctx context.Context, id int64, input domain.UpdateIncidentInput) (*domain.Incident, error)
	Deactivate(ctx context.Context, id int64) error
}

type IncidentListResult struct {
	Items  []domain.Incident `json:"items"`
	Total  int               `json:"total"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
}

type incidentService struct {
	repo  repository.IncidentRepository
	cache cache.IncidentCache
}

func NewIncidentService(
	repo repository.IncidentRepository,
	cache cache.IncidentCache,
) IncidentService {
	return &incidentService{
		repo:  repo,
		cache: cache,
	}
}

func (s *incidentService) Create(ctx context.Context, input domain.CreateIncidentInput) (*domain.Incident, error) {
	if err := validateCreateInput(input); err != nil {
		return nil, err
	}

	incident, err := s.repo.Create(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to create incident: %w", err)
	}

	if err := s.cache.InvalidateActive(ctx); err != nil {

		fmt.Printf("failed to invalidate cache: %v\n", err)
	}

	return incident, nil
}

func (s *incidentService) GetByID(ctx context.Context, id int64) (*domain.Incident, error) {

	incident, err := s.cache.Get(ctx, id)
	if err != nil {
		fmt.Printf("cache get error: %v\n", err)
	}
	if incident != nil {
		return incident, nil
	}

	incident, err = s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := s.cache.Set(ctx, incident); err != nil {
		fmt.Printf("cache set error: %v\n", err)
	}

	return incident, nil
}

func (s *incidentService) GetAll(ctx context.Context, filter domain.IncidentFilter) (*IncidentListResult, error) {
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	items, err := s.repo.GetAll(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to get incidents: %w", err)
	}

	total, err := s.repo.Count(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to count incidents: %w", err)
	}

	return &IncidentListResult{
		Items:  items,
		Total:  total,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	}, nil
}

func (s *incidentService) Update(ctx context.Context, id int64, input domain.UpdateIncidentInput) (*domain.Incident, error) {
	if err := validateUpdateInput(input); err != nil {
		return nil, err
	}

	incident, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, err
	}

	if err := s.cache.Delete(ctx, id); err != nil {
		fmt.Printf("failed to delete from cache: %v\n", err)
	}
	if err := s.cache.InvalidateActive(ctx); err != nil {
		fmt.Printf("failed to invalidate active cache: %v\n", err)
	}

	return incident, nil
}

func (s *incidentService) Deactivate(ctx context.Context, id int64) error {
	if err := s.repo.Deactivate(ctx, id); err != nil {
		return err
	}

	if err := s.cache.Delete(ctx, id); err != nil {
		fmt.Printf("failed to delete from cache: %v\n", err)
	}
	if err := s.cache.InvalidateActive(ctx); err != nil {
		fmt.Printf("failed to invalidate active cache: %v\n", err)
	}

	return nil
}

func validateCreateInput(input domain.CreateIncidentInput) error {
	if input.Title == "" {
		return fmt.Errorf("title is required")
	}
	if err := validateCoordinates(input.Latitude, input.Longitude); err != nil {
		return err
	}
	if input.Radius <= 0 {
		return domain.ErrInvalidRadius
	}
	return nil
}

func validateUpdateInput(input domain.UpdateIncidentInput) error {
	if input.Latitude != nil {
		if *input.Latitude < -90 || *input.Latitude > 90 {
			return domain.ErrInvalidCoordinates
		}
	}
	if input.Longitude != nil {
		if *input.Longitude < -180 || *input.Longitude > 180 {
			return domain.ErrInvalidCoordinates
		}
	}
	if input.Radius != nil && *input.Radius <= 0 {
		return domain.ErrInvalidRadius
	}
	return nil
}

func validateCoordinates(lat, lon float64) error {
	if lat < -90 || lat > 90 {
		return domain.ErrInvalidCoordinates
	}
	if lon < -180 || lon > 180 {
		return domain.ErrInvalidCoordinates
	}
	return nil
}
