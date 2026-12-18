// Package space reads how full the destinations of storages are and records it once a day.
package space

import (
	"github.com/google/uuid"

	"databasus-backend/internal/modules/storages/internal/providers"
)

type ReadingStatus string

const (
	ReadingStatusAvailable ReadingStatus = "AVAILABLE"
	// ReadingStatusUnavailable means the destination has no way to tell its space.
	ReadingStatusUnavailable ReadingStatus = "UNAVAILABLE"
	ReadingStatusError       ReadingStatus = "ERROR"
)

// Reading is the space of one storage, or why there is none.
type Reading struct {
	StorageID uuid.UUID
	Status    ReadingStatus
	// Space is set only with ReadingStatusAvailable.
	Space providers.Space
	// ErrorMessage is set only with ReadingStatusError.
	ErrorMessage string
}
