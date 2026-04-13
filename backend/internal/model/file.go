package model

import (
	"time"

	"github.com/google/uuid"
)

type ProjectFile struct {
	ID          uuid.UUID
	ProjectID   uuid.UUID
	Filename    string
	Content     []byte
	ContentType string
	UpdatedAt   time.Time
}
