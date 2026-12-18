package attempts

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/database"
)

// listRecent reads the newest attempts of each database whose healthcheck is on, newest first.
func (r *attemptRepository) listRecent(
	ctx context.Context,
	databaseIDs []uuid.UUID,
	limitPerDatabase int,
) ([]Attempt, error) {
	var attempts []Attempt

	err := database.Conn(ctx, r.db).Raw(`SELECT recent.id, recent.database_id, recent.status, recent.created_at
		FROM healthcheck_configs
		CROSS JOIN LATERAL (
			SELECT id, database_id, status, created_at FROM healthcheck_attempts
			WHERE healthcheck_attempts.database_id = healthcheck_configs.database_id
			ORDER BY created_at DESC, id DESC
			LIMIT ?
		) AS recent
		WHERE healthcheck_configs.database_id IN ? AND healthcheck_configs.is_healthcheck_enabled
		ORDER BY recent.database_id, recent.created_at DESC, recent.id DESC`,
		limitPerDatabase, databaseIDs,
	).Scan(&attempts).Error
	if err != nil {
		return nil, fmt.Errorf("list recent healthcheck attempts: %w", err)
	}

	return attempts, nil
}
