package nas

import (
	"context"
	"fmt"

	"databasus-backend/internal/modules/storages/internal/providers"
)

func (p *Provider) GetSpace(ctx context.Context, location providers.Location) (providers.Space, error) {
	share, err := p.newNasShare(location)
	if err != nil {
		return providers.Space{}, err
	}

	return share.getSpace(ctx)
}

// getSpace dials its own session, like testConnection, so a slow reading never holds a pooled session
// a backup waits for.
func (s *nasShare) getSpace(ctx context.Context) (providers.Space, error) {
	session, err := s.dialSession(ctx)
	if err != nil {
		return providers.Space{}, fmt.Errorf("failed to connect to NAS: %w", err)
	}
	defer closeSession(session)

	shareSpace, err := session.getShare(ctx).Statfs("")
	if err != nil {
		return providers.Space{}, fmt.Errorf("failed to read space of share '%s': %w", s.settings.Share, err)
	}

	blockSizeBytes := shareSpace.BlockSize()

	return providers.Space{
		TotalBytes: int64(shareSpace.TotalBlockCount() * blockSizeBytes),
		UsedBytes:  int64((shareSpace.TotalBlockCount() - shareSpace.FreeBlockCount()) * blockSizeBytes),
		FreeBytes:  int64(shareSpace.AvailableBlockCount() * blockSizeBytes),
		VolumeID:   "",
	}, nil
}
