package model

import (
	"time"

	"github.com/google/uuid"
)

type Invite struct {
	Token     uuid.UUID
	CreatedBy uuid.UUID
	UsedAt    *time.Time
	CreatedAt time.Time
}
