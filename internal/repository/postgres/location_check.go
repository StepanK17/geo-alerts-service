package postgres

import (
	"context"
	"fmt"

	"github.com/StepanK17/geo-alerts-service/internal/database"
	"github.com/StepanK17/geo-alerts-service/internal/domain"
	"github.com/StepanK17/geo-alerts-service/internal/repository"
)

type locationCheckRepository struct {
	txManager *database.TxManager
}

func NewLocationCheckRepository(txManager *database.TxManager) repository.LocationCheckRepository {
	return &locationCheckRepository{txManager: txManager}
}

func (r *locationCheckRepository) Create(ctx context.Context, input domain.CheckLocationInput) (*domain.LocationCheck, error) {
	executor := r.txManager.GetExecutor(ctx)

	query := `
		INSERT INTO location_checks (user_id, latitude, longitude)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, latitude, longitude, checked_at
	`

	var check domain.LocationCheck
	err := executor.QueryRow(ctx, query,
		input.UserID,
		input.Latitude,
		input.Longitude,
	).Scan(
		&check.ID,
		&check.UserID,
		&check.Latitude,
		&check.Longitude,
		&check.CheckedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create location check: %w", err)
	}

	return &check, nil
}

func (r *locationCheckRepository) SaveIncidentMatches(ctx context.Context, checkID int64, incidents []domain.IncidentWithDistance) error {
	if len(incidents) == 0 {
		return nil
	}

	executor := r.txManager.GetExecutor(ctx)

	query := `
		INSERT INTO location_check_incidents (location_check_id, incident_id, distance)
		VALUES ($1, $2, $3)
	`

	for _, inc := range incidents {
		_, err := executor.Exec(ctx, query, checkID, inc.ID, inc.Distance)
		if err != nil {
			return fmt.Errorf("failed to save incident match: %w", err)
		}
	}

	return nil
}

func (r *locationCheckRepository) GetStats(ctx context.Context, minutes int) ([]domain.IncidentStats, error) {
	executor := r.txManager.GetExecutor(ctx)

	query := `
		SELECT 
			lci.incident_id,
			COUNT(DISTINCT lc.user_id) as user_count
		FROM location_check_incidents lci
		JOIN location_checks lc ON lc.id = lci.location_check_id
		WHERE lc.checked_at >= NOW() - INTERVAL '1 minute' * $1
		GROUP BY lci.incident_id
		ORDER BY user_count DESC
	`

	rows, err := executor.Query(ctx, query, minutes)
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}
	defer rows.Close()

	var stats []domain.IncidentStats
	for rows.Next() {
		var s domain.IncidentStats
		err := rows.Scan(&s.IncidentID, &s.UserCount)
		if err != nil {
			return nil, fmt.Errorf("failed to scan stats: %w", err)
		}
		stats = append(stats, s)
	}

	return stats, nil
}
