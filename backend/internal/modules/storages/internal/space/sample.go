package space

import (
	"time"

	"github.com/google/uuid"
)

// Sample is the recorded space of a storage on one UTC day.
type Sample struct {
	StorageID  uuid.UUID
	SampledAt  time.Time
	TotalBytes int64
	UsedBytes  int64
	FreeBytes  int64
}
