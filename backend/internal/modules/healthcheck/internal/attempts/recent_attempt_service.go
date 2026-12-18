package attempts

import (
	"context"

	"github.com/google/uuid"
)

// GetRecentAttempts answers the newest attempts of each database, newest first, and leaves out the
// databases whose healthcheck is off. It checks no access.
func (s *Service) GetRecentAttempts(
	ctx context.Context,
	databaseIDs []uuid.UUID,
	limitPerDatabase int,
) (map[uuid.UUID][]Attempt, error) {
	attemptsByDatabaseID := make(map[uuid.UUID][]Attempt, len(databaseIDs))
	if len(databaseIDs) == 0 {
		return attemptsByDatabaseID, nil
	}

	recentAttempts, err := s.repository.listRecent(ctx, databaseIDs, limitPerDatabase)
	if err != nil {
		return nil, err
	}

	for _, attempt := range recentAttempts {
		attemptsByDatabaseID[attempt.DatabaseID] = append(attemptsByDatabaseID[attempt.DatabaseID], attempt)
	}

	return attemptsByDatabaseID, nil
}
