package providers

import "context"

// SpaceReporter is implemented by a provider whose destination can tell how full it is. Object
// storages and FTP cannot, so their providers leave it out.
type SpaceReporter interface {
	GetSpace(ctx context.Context, location Location) (Space, error)
}

type Space struct {
	TotalBytes int64
	UsedBytes  int64
	FreeBytes  int64
	// VolumeID is equal for two storages known to share one disk and empty when the provider cannot
	// tell, so a sum of free space counts a shared disk once.
	VolumeID string
}
