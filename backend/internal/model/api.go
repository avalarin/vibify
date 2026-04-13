package model

import (
	"time"

	"github.com/google/uuid"
)

type UserAPI struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Name        string
	Description string
	Method      string
	URL         string
	Headers     map[string]string
	CreatedAt   time.Time
}
