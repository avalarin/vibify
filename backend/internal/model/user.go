package model

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID
	Email     string
	MCPToken  uuid.UUID
	CreatedAt time.Time
}
