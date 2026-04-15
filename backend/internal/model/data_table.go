package model

import (
	"time"

	"github.com/google/uuid"
)

// DataTable holds metadata about a user-managed dynamic table.
type DataTable struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	Name        string
	Description string
	TableName   string // physical PG table suffix (24 hex chars); full name is "datatable_" + TableName
	RowLimit    int
	CreatedAt   time.Time
}

// ColumnInfo describes a column read back from information_schema.
type ColumnInfo struct {
	Name     string
	DataType string // abstract type: "text", "number", "decimal", "date"
	Nullable bool
}

// ColumnDef is used when creating a table or adding a column.
type ColumnDef struct {
	Name     string
	DataType string // "text", "number", "decimal", "date"
}
