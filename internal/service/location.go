package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/StepanK17/geo-alerts-service/internal/cache"
	"github.com/StepanK17/geo-alerts-service/internal/database"
	"github.com/StepanK17/geo-alerts-service/internal/domain"
	"github.com/StepanK17/geo-alerts-service/internal/queue"
	"github.com/StepanK17/geo-alerts-service/internal/repository"
	"github.com/StepanK17/geo-alerts-service/pkg/geo"
)

type LocationService interface {
	CheckLocation(ctx context.Context, input domain.CheckLocationInput) (*domain.CheckLocationResult, []domain.IncidentWithDistance, error)
	PersistCheck(ctx context.Context, input domain.CheckLocationInput, incidents []domain.IncidentWithDistance) error
}

type locationService struct {
	incidentRepo      repository.IncidentRepository
	locationCheckRepo repository.LocationCheckRepository
	webhookRepo       repository.WebhookRepository
	incidentCache     cache.IncidentCache
	webhookQueue      queue.WebhookQueue
	txManager         *database.TxManager
}

func NewLocationService(
	incidentRepo repository.IncidentRepository,
	locationCheckRepo repository.LocationCheckRepository,
	webhookRepo repository.WebhookRepository,
	incidentCache cache.IncidentCache,
	webhookQueue queue.WebhookQueue,
	txManager *database.TxManager,
) LocationService {
	return &locationService{
		incidentRepo:      incidentRepo,
		locationCheckRepo: locationCheckRepo,
		webhookRepo:       webhookRepo,
		incidentCache:     incidentCache,
		webhookQueue:      webhookQueue,
		txManager:         txManager,
	}
}

func (s *locationService) CheckLocation(ctx context.Context, input domain.CheckLocationInput) (*domain.CheckLocationResult, []domain.IncidentWithDistance, error) {
	if err := s.validateInput(input); err != nil {
		return nil, nil, err
	}

	activeIncidents, err := s.getActiveIncidents(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get active incidents: %w", err)
	}

	matchedIncidents := s.findIncidentsInRadius(input.Latitude, input.Longitude, activeIncidents)

	incidents := make([]domain.Incident, len(matchedIncidents))
	for i, inc := range matchedIncidents {
		incidents[i] = inc.Incident
	}

	return &domain.CheckLocationResult{
		Incidents: incidents,
		InDanger:  len(incidents) > 0,
	}, matchedIncidents, nil
}

func (s *locationService) PersistCheck(ctx context.Context, input domain.CheckLocationInput, incidents []domain.IncidentWithDistance) error {
	return s.txManager.Do(ctx, func(ctx context.Context) error {
		locationCheck, err := s.locationCheckRepo.Create(ctx, input)
		if err != nil {
			return fmt.Errorf("failed to save location check: %w", err)
		}

		if len(incidents) == 0 {
			return nil
		}

		if err := s.locationCheckRepo.SaveIncidentMatches(ctx, locationCheck.ID, incidents); err != nil {
			return fmt.Errorf("failed to save incident matches: %w", err)
		}

		if err := s.createWebhookTask(ctx, locationCheck, incidents); err != nil {
			return fmt.Errorf("failed to create webhook task: %w", err)
		}

		return nil
	})
}

func (s *locationService) validateInput(input domain.CheckLocationInput) error {
	if input.UserID == "" {
		return fmt.Errorf("user_id is required")
	}
	return validateCoordinates(input.Latitude, input.Longitude)
}

func (s *locationService) getActiveIncidents(ctx context.Context) ([]domain.Incident, error) {

	incidents, err := s.incidentCache.GetActive(ctx)
	if err != nil {
		fmt.Printf("cache error: %v\n", err)
	}
	if incidents != nil {
		return incidents, nil
	}

	filter := domain.IncidentFilter{
		Status: ptr(domain.IncidentStatusActive),
		Limit:  1000,
	}
	incidents, err = s.incidentRepo.GetAll(ctx, filter)
	if err != nil {
		return nil, err
	}

	if err := s.incidentCache.SetActive(ctx, incidents); err != nil {
		fmt.Printf("cache set error: %v\n", err)
	}

	return incidents, nil
}

func (s *locationService) findIncidentsInRadius(lat, lon float64, incidents []domain.Incident) []domain.IncidentWithDistance {
	var matched []domain.IncidentWithDistance

	for _, incident := range incidents {
		distance := geo.DistanceMeters(lat, lon, incident.Latitude, incident.Longitude)

		if distance <= incident.Radius {
			matched = append(matched, domain.IncidentWithDistance{
				Incident: incident,
				Distance: distance,
			})
		}
	}

	return matched
}

func (s *locationService) createWebhookTask(ctx context.Context, check *domain.LocationCheck, incidents []domain.IncidentWithDistance) error {

	incidentList := make([]domain.Incident, len(incidents))
	for i, inc := range incidents {
		incidentList[i] = inc.Incident
	}

	payload := domain.WebhookPayload{
		EventType:  "location_danger",
		UserID:     check.UserID,
		Latitude:   check.Latitude,
		Longitude:  check.Longitude,
		Incidents:  incidentList,
		OccurredAt: time.Now(),
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	task := domain.WebhookTask{
		LocationCheckID: check.ID,
		UserID:          check.UserID,
		Payload:         payloadBytes,
		Status:          domain.WebhookStatusPending,
	}

	created, err := s.webhookRepo.Create(ctx, task)
	if err != nil {
		return err
	}

	created.Payload = payloadBytes
	if err := s.webhookQueue.Push(ctx, *created); err != nil {
		return fmt.Errorf("failed to push to queue: %w", err)
	}

	return nil
}

func ptr[T any](v T) *T {
	return &v
}
