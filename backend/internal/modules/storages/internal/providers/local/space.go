package local

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"databasus-backend/internal/lib/diskusage"
	"databasus-backend/internal/modules/storages/internal/providers"
)

func (p *Provider) GetSpace(_ context.Context, location providers.Location) (providers.Space, error) {
	folder, err := newStorageFolder(p.folders, location.Settings)
	if err != nil {
		return providers.Space{}, err
	}

	measuredFolder, err := getNearestExistingFolder(folder.getPath())
	if err != nil {
		return providers.Space{}, err
	}

	usage, err := diskusage.Get(measuredFolder)
	if err != nil {
		return providers.Space{}, err
	}

	volumeID, err := getVolumeID(measuredFolder)
	if err != nil {
		return providers.Space{}, err
	}

	return providers.Space{
		TotalBytes: usage.TotalBytes,
		UsedBytes:  usage.UsedBytes,
		FreeBytes:  usage.FreeBytes,
		VolumeID:   "local:" + volumeID,
	}, nil
}

// getNearestExistingFolder finds the folder to measure before the first backup creates the storage
// folder: its nearest existing parent sits on the disk the backups will go to.
func getNearestExistingFolder(folder string) (string, error) {
	for {
		_, err := os.Stat(folder)
		if err == nil {
			return folder, nil
		}

		parentFolder := filepath.Dir(folder)
		if !errors.Is(err, fs.ErrNotExist) || parentFolder == folder {
			return "", fmt.Errorf("find the storage folder: %w", err)
		}

		folder = parentFolder
	}
}
