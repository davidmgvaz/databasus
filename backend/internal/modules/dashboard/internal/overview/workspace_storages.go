package overview

import "databasus-backend/internal/modules/storages"

type WorkspaceStorages struct {
	Storages []StorageOverview
	// FreeSpaceBytes is nil when no storage reports its space.
	FreeSpaceBytes *int64
}

type StorageOverview struct {
	Storage        storages.Storage
	DatabasesCount int64
	StoredSizeMb   float64
	Reading        storages.SpaceReading
	FullForecast   FullForecast
}

// sumFreeSpaceBytes counts a disk once when several storages are known to share it. It answers nil when
// no storage reports its space.
func sumFreeSpaceBytes(readings []storages.SpaceReading) *int64 {
	var freeSpaceBytes *int64

	countedVolumeIDs := map[string]bool{}

	for _, reading := range readings {
		volumeID := reading.Space.VolumeID
		if reading.Status != storages.SpaceReadingStatusAvailable || countedVolumeIDs[volumeID] {
			continue
		}

		if volumeID != "" {
			countedVolumeIDs[volumeID] = true
		}

		if freeSpaceBytes == nil {
			freeSpaceBytes = new(int64)
		}

		*freeSpaceBytes += reading.Space.FreeBytes
	}

	return freeSpaceBytes
}
