package model

import (
	"time"

	"github.com/google/uuid"
)

type AuthCode struct {
	ID        uuid.UUID
	Email     string
	Code      string
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}
