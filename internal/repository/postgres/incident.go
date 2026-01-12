package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/StepanK17/geo-alerts-service/internal/database"
	"github.com/StepanK17/geo-alerts-service/internal/domain"
	"github.com/StepanK17/geo-alerts-service/internal/repository"
)

type incidentRepository struct {
	txManager *database.TxManager
}

func NewIncidentRepository(txManager *database.TxManager) repository.IncidentRepository {
	return &incidentRepository{txManager: txManager}
}

func (r *incidentRepository) Create(ctx context.Context, input domain.CreateIncidentInput) (*domain.Incident, error) {
	executor := r.txManager.GetExecutor(ctx)

	query := `
		INSERT INTO incidents (title, description, latitude, longitude, radius, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, title, description, latitude, longitude, radius, status, created_at, updated_at
	`

	var incident domain.Incident
	err := executor.QueryRow(ctx, query,
		input.Title,
		input.Description,
		input.Latitude,
		input.Longitude,
		input.Radius,
		domain.IncidentStatusActive,
	).Scan(
		&incident.ID,
		&incident.Title,
		&incident.Description,
		&incident.Latitude,
		&incident.Longitude,
		&incident.Radius,
		&incident.Status,
		&incident.CreatedAt,
		&incident.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create incident: %w", err)
	}

	return &incident, nil
}

func (r *incidentRepository) GetByID(ctx context.Context, id int64) (*domain.Incident, error) {
	executor := r.txManager.GetExecutor(ctx)

	query := `
		SELECT id, title, description, latitude, longitude, radius, status, created_at, updated_at
		FROM incidents
		WHERE id = $1
	`

	var incident domain.Incident
	err := executor.QueryRow(ctx, query, id).Scan(
		&incident.ID,
		&incident.Title,
		&incident.Description,
		&incident.Latitude,
		&incident.Longitude,
		&incident.Radius,
		&incident.Status,
		&incident.CreatedAt,
		&incident.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrIncidentNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get incident: %w", err)
	}

	return &incident, nil
}

func (r *incidentRepository) GetAll(ctx context.Context, filter domain.IncidentFilter) ([]domain.Incident, error) {
	executor := r.txManager.GetExecutor(ctx)

	query := `
		SELECT id, title, description, latitude, longitude, radius, status, created_at, updated_at
		FROM incidents
		WHERE ($1::varchar IS NULL OR status = $1)
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	var statusFilter *string
	if filter.Status != nil {
		s := string(*filter.Status)
		statusFilter = &s
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}

	rows, err := executor.Query(ctx, query, statusFilter, limit, filter.Offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get incidents: %w", err)
	}
	defer rows.Close()

	var incidents []domain.Incident
	for rows.Next() {
		var incident domain.Incident
		err := rows.Scan(
			&incident.ID,
			&incident.Title,
			&incident.Description,
			&incident.Latitude,
			&incident.Longitude,
			&incident.Radius,
			&incident.Status,
			&incident.CreatedAt,
			&incident.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan incident: %w", err)
		}
		incidents = append(incidents, incident)
	}

	return incidents, nil
}

func (r *incidentRepository) Update(ctx context.Context, id int64, input domain.UpdateIncidentInput) (*domain.Incident, error) {
	executor := r.txManager.GetExecutor(ctx)

	query := `
		UPDATE incidents
		SET 
			title = COALESCE($2, title),
			description = COALESCE($3, description),
			latitude = COALESCE($4, latitude),
			longitude = COALESCE($5, longitude),
			radius = COALESCE($6, radius)
		WHERE id = $1
		RETURNING id, title, description, latitude, longitude, radius, status, created_at, updated_at
	`

	var incident domain.Incident
	err := executor.QueryRow(ctx, query,
		id,
		input.Title,
		input.Description,
		input.Latitude,
		input.Longitude,
		input.Radius,
	).Scan(
		&incident.ID,
		&incident.Title,
		&incident.Description,
		&incident.Latitude,
		&incident.Longitude,
		&incident.Radius,
		&incident.Status,
		&incident.CreatedAt,
		&incident.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrIncidentNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("failed to update incident: %w", err)
	}

	return &incident, nil
}

func (r *incidentRepository) Deactivate(ctx context.Context, id int64) error {
	executor := r.txManager.GetExecutor(ctx)

	query := `
		UPDATE incidents
		SET status = $2
		WHERE id = $1 AND status = $3
	`

	result, err := executor.Exec(ctx, query, id, domain.IncidentStatusInactive, domain.IncidentStatusActive)
	if err != nil {
		return fmt.Errorf("failed to deactivate incident: %w", err)
	}

	if result.RowsAffected() == 0 {
		return domain.ErrIncidentNotFound
	}

	return nil
}

func (r *incidentRepository) GetActiveInRadius(ctx context.Context, lat, lon, radiusKm float64) ([]domain.Incident, error) {
	executor := r.txManager.GetExecutor(ctx)

	query := `
		SELECT 
			id, title, description, latitude, longitude, radius, status, created_at, updated_at,
			(6371 * acos(
				cos(radians($1)) * cos(radians(latitude)) *
				cos(radians(longitude) - radians($2)) +
				sin(radians($1)) * sin(radians(latitude))
			)) AS distance_km
		FROM incidents
		WHERE status = 'active'
		HAVING (6371 * acos(
			cos(radians($1)) * cos(radians(latitude)) *
			cos(radians(longitude) - radians($2)) +
			sin(radians($1)) * sin(radians(latitude))
		)) <= $3 + (radius / 1000)
		ORDER BY distance_km
	`

	rows, err := executor.Query(ctx, query, lat, lon, radiusKm)
	if err != nil {
		return nil, fmt.Errorf("failed to get incidents in radius: %w", err)
	}
	defer rows.Close()

	var incidents []domain.Incident
	for rows.Next() {
		var incident domain.Incident
		var distanceKm float64
		err := rows.Scan(
			&incident.ID,
			&incident.Title,
			&incident.Description,
			&incident.Latitude,
			&incident.Longitude,
			&incident.Radius,
			&incident.Status,
			&incident.CreatedAt,
			&incident.UpdatedAt,
			&distanceKm,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan incident: %w", err)
		}
		incidents = append(incidents, incident)
	}

	return incidents, nil
}

func (r *incidentRepository) Count(ctx context.Context, filter domain.IncidentFilter) (int, error) {
	executor := r.txManager.GetExecutor(ctx)

	query := `
		SELECT COUNT(*)
		FROM incidents
		WHERE ($1::varchar IS NULL OR status = $1)
	`

	var statusFilter *string
	if filter.Status != nil {
		s := string(*filter.Status)
		statusFilter = &s
	}

	var count int
	err := executor.QueryRow(ctx, query, statusFilter).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count incidents: %w", err)
	}

	return count, nil
}
