package local

import (
	"fmt"
	"path/filepath"
	"strings"
)

func getVolumeID(folder string) (string, error) {
	absoluteFolder, err := filepath.Abs(folder)
	if err != nil {
		return "", fmt.Errorf("read the volume of %s: %w", folder, err)
	}

	return strings.ToLower(filepath.VolumeName(absoluteFolder)), nil
}
