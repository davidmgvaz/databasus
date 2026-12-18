//go:build !windows

package local

import (
	"fmt"

	"golang.org/x/sys/unix"
)

func getVolumeID(folder string) (string, error) {
	var folderStat unix.Stat_t
	if err := unix.Stat(folder, &folderStat); err != nil {
		return "", fmt.Errorf("read the volume of %s: %w", folder, err)
	}

	return fmt.Sprint(folderStat.Dev), nil
}
