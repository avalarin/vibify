package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/avalarin/vibify/internal/model"
)

// ErrTableNotEmpty is returned by DropTable when the physical table still contains rows.
var ErrTableNotEmpty = errors.New("table is not empty")

// reservedColumns are always present and may not be added, dropped, or renamed by the user.
var reservedColumns = map[string]bool{
	"id":         true,
	"created_at": true,
	"updated_at": true,
}

// validColumnNameRe matches identifiers that are safe to use as column names.
var validColumnNameRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,62}$`)

// DataTablesRepo handles DDL and metadata for user-managed dynamic tables.
type DataTablesRepo struct {
	db *pgxpool.Pool
}

func NewDataTablesRepo(db *pgxpool.Pool) *DataTablesRepo {
	return &DataTablesRepo{db: db}
}

// physicalTableName returns the full PostgreSQL table name for a given slug.
func physicalTableName(slug string) string {
	return "datatable_" + slug
}

// generateTableSlug returns a 24-character lowercase hex string (12 random bytes).
func generateTableSlug() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate table slug: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// validColumnName reports whether name is a safe column identifier.
func validColumnName(name string) bool {
	return validColumnNameRe.MatchString(name)
}

// pgTypeForDataType maps an abstract data type string to its PostgreSQL equivalent.
// Returns ("", false) for unknown types.
func pgTypeForDataType(dt string) (string, bool) {
	switch dt {
	case "text":
		return "TEXT", true
	case "number":
		return "BIGINT", true
	case "decimal":
		return "NUMERIC(15,4)", true
	case "date":
		return "TIMESTAMPTZ", true
	default:
		return "", false
	}
}

// dataTypeForPGType maps a PostgreSQL column type (from information_schema) back to an abstract type.
func dataTypeForPGType(pgType string) string {
	switch pgType {
	case "text", "character varying", "varchar":
		return "text"
	case "bigint", "integer", "smallint", "int8", "int4", "int2":
		return "number"
	case "numeric", "decimal":
		return "decimal"
	case "timestamp with time zone", "timestamptz":
		return "date"
	default:
		return "text"
	}
}

// scanDataTable scans a data_tables row from a pgx row interface.
func scanDataTable(row interface {
	Scan(dest ...any) error
}) (*model.DataTable, error) {
	t := &model.DataTable{}
	err := row.Scan(&t.ID, &t.UserID, &t.Name, &t.Description, &t.TableName, &t.RowLimit, &t.CreatedAt)
	if err != nil {
		return nil, err
	}
	return t, nil
}

// CreateTable creates the metadata row in data_tables and the physical PostgreSQL table in a transaction.
// The physical table always has id, created_at, and updated_at columns; cols are added on top.
func (r *DataTablesRepo) CreateTable(ctx context.Context, userID uuid.UUID, name, description string, cols []model.ColumnDef) (*model.DataTable, error) {
	slug, err := generateTableSlug()
	if err != nil {
		return nil, err
	}

	// Validate user-supplied column definitions before opening the transaction.
	for _, c := range cols {
		if !validColumnName(c.Name) {
			return nil, fmt.Errorf("invalid column name: %q", c.Name)
		}
		if _, ok := pgTypeForDataType(c.DataType); !ok {
			return nil, fmt.Errorf("unknown column type: %q", c.DataType)
		}
		if reservedColumns[c.Name] {
			return nil, fmt.Errorf("column name %q is reserved", c.Name)
		}
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("create table: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Insert metadata.
	row := tx.QueryRow(ctx,
		`INSERT INTO data_tables (user_id, name, description, table_name)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, user_id, name, description, table_name, row_limit, created_at`,
		userID, name, description, slug,
	)
	t, err := scanDataTable(row)
	if err != nil {
		return nil, fmt.Errorf("create table: insert metadata: %w", err)
	}

	// Build CREATE TABLE DDL. Table and column identifiers are sanitised via pgx.Identifier.
	tableIdent := pgx.Identifier{physicalTableName(slug)}.Sanitize()
	ddl := fmt.Sprintf(
		`CREATE TABLE %s (
			id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`,
		tableIdent,
	)
	for _, c := range cols {
		pgType, _ := pgTypeForDataType(c.DataType)
		colIdent := pgx.Identifier{c.Name}.Sanitize()
		ddl += fmt.Sprintf(",\n\t\t%s %s", colIdent, pgType)
	}
	ddl += "\n)"

	if _, err := tx.Exec(ctx, ddl); err != nil {
		return nil, fmt.Errorf("create table: create physical table: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("create table: commit: %w", err)
	}

	return t, nil
}

// ListTables returns all data_tables rows owned by userID, ordered by created_at.
func (r *DataTablesRepo) ListTables(ctx context.Context, userID uuid.UUID) ([]*model.DataTable, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, name, description, table_name, row_limit, created_at
		 FROM data_tables WHERE user_id = $1 ORDER BY created_at`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list tables: %w", err)
	}
	defer rows.Close()

	var tables []*model.DataTable
	for rows.Next() {
		t, err := scanDataTable(rows)
		if err != nil {
			return nil, fmt.Errorf("list tables: scan: %w", err)
		}
		tables = append(tables, t)
	}
	return tables, rows.Err()
}

// GetTable returns a single data_tables row by its UUID, verifying ownership.
func (r *DataTablesRepo) GetTable(ctx context.Context, tableID uuid.UUID, userID uuid.UUID) (*model.DataTable, error) {
	row := r.db.QueryRow(ctx,
		`SELECT id, user_id, name, description, table_name, row_limit, created_at
		 FROM data_tables WHERE id = $1 AND user_id = $2`,
		tableID, userID,
	)
	t, err := scanDataTable(row)
	if err != nil {
		return nil, fmt.Errorf("get table: %w", err)
	}
	return t, nil
}

// RenameTable updates the name (and optionally description) of the metadata row.
func (r *DataTablesRepo) RenameTable(ctx context.Context, tableID uuid.UUID, userID uuid.UUID, newName, newDescription string) (*model.DataTable, error) {
	row := r.db.QueryRow(ctx,
		`UPDATE data_tables SET name=$3, description=$4
		 WHERE id=$1 AND user_id=$2
		 RETURNING id, user_id, name, description, table_name, row_limit, created_at`,
		tableID, userID, newName, newDescription,
	)
	t, err := scanDataTable(row)
	if err != nil {
		return nil, fmt.Errorf("rename table: %w", err)
	}
	return t, nil
}

// DropTable verifies the physical table is empty, then drops it and deletes the metadata row.
// Returns ErrTableNotEmpty if the table contains rows.
func (r *DataTablesRepo) DropTable(ctx context.Context, tableID uuid.UUID, userID uuid.UUID) error {
	t, err := r.GetTable(ctx, tableID, userID)
	if err != nil {
		return fmt.Errorf("drop table: %w", err)
	}

	tableIdent := pgx.Identifier{physicalTableName(t.TableName)}.Sanitize()

	// Check row count.
	var count int64
	err = r.db.QueryRow(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s", tableIdent)).Scan(&count)
	if err != nil {
		return fmt.Errorf("drop table: count rows: %w", err)
	}
	if count > 0 {
		return ErrTableNotEmpty
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("drop table: begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	if _, err := tx.Exec(ctx, fmt.Sprintf("DROP TABLE IF EXISTS %s", tableIdent)); err != nil {
		return fmt.Errorf("drop table: drop physical table: %w", err)
	}

	tag, err := tx.Exec(ctx, `DELETE FROM data_tables WHERE id=$1 AND user_id=$2`, tableID, userID)
	if err != nil {
		return fmt.Errorf("drop table: delete metadata: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("drop table: delete metadata: %w", pgx.ErrNoRows)
	}

	return tx.Commit(ctx)
}

// AddColumn adds a new column to the physical table via ALTER TABLE.
// The schema is not stored in metadata; it is read back from information_schema when needed.
func (r *DataTablesRepo) AddColumn(ctx context.Context, tableID uuid.UUID, userID uuid.UUID, col model.ColumnDef) error {
	if !validColumnName(col.Name) {
		return fmt.Errorf("invalid column name: %q", col.Name)
	}
	if reservedColumns[col.Name] {
		return fmt.Errorf("column name %q is reserved", col.Name)
	}
	pgType, ok := pgTypeForDataType(col.DataType)
	if !ok {
		return fmt.Errorf("unknown column type: %q", col.DataType)
	}

	t, err := r.GetTable(ctx, tableID, userID)
	if err != nil {
		return fmt.Errorf("add column: %w", err)
	}

	tableIdent := pgx.Identifier{physicalTableName(t.TableName)}.Sanitize()
	colIdent := pgx.Identifier{col.Name}.Sanitize()
	ddl := fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", tableIdent, colIdent, pgType)
	if _, err := r.db.Exec(ctx, ddl); err != nil {
		return fmt.Errorf("add column: %w", err)
	}
	return nil
}

// DropColumn removes a column from the physical table.
func (r *DataTablesRepo) DropColumn(ctx context.Context, tableID uuid.UUID, userID uuid.UUID, colName string) error {
	if !validColumnName(colName) {
		return fmt.Errorf("invalid column name: %q", colName)
	}
	if reservedColumns[colName] {
		return fmt.Errorf("column %q is reserved and cannot be dropped", colName)
	}

	t, err := r.GetTable(ctx, tableID, userID)
	if err != nil {
		return fmt.Errorf("drop column: %w", err)
	}

	tableIdent := pgx.Identifier{physicalTableName(t.TableName)}.Sanitize()
	colIdent := pgx.Identifier{colName}.Sanitize()
	ddl := fmt.Sprintf("ALTER TABLE %s DROP COLUMN %s", tableIdent, colIdent)
	if _, err := r.db.Exec(ctx, ddl); err != nil {
		return fmt.Errorf("drop column: %w", err)
	}
	return nil
}

// RenameColumn renames a column in the physical table.
func (r *DataTablesRepo) RenameColumn(ctx context.Context, tableID uuid.UUID, userID uuid.UUID, oldName, newName string) error {
	if !validColumnName(oldName) {
		return fmt.Errorf("invalid column name: %q", oldName)
	}
	if !validColumnName(newName) {
		return fmt.Errorf("invalid new column name: %q", newName)
	}
	if reservedColumns[oldName] {
		return fmt.Errorf("column %q is reserved and cannot be renamed", oldName)
	}
	if reservedColumns[newName] {
		return fmt.Errorf("column name %q is reserved", newName)
	}

	t, err := r.GetTable(ctx, tableID, userID)
	if err != nil {
		return fmt.Errorf("rename column: %w", err)
	}

	tableIdent := pgx.Identifier{physicalTableName(t.TableName)}.Sanitize()
	oldIdent := pgx.Identifier{oldName}.Sanitize()
	newIdent := pgx.Identifier{newName}.Sanitize()
	ddl := fmt.Sprintf("ALTER TABLE %s RENAME COLUMN %s TO %s", tableIdent, oldIdent, newIdent)
	if _, err := r.db.Exec(ctx, ddl); err != nil {
		return fmt.Errorf("rename column: %w", err)
	}
	return nil
}

// ListColumns queries information_schema.columns for the physical table and returns column metadata.
// Reserved system columns (id, created_at, updated_at) are excluded from the result.
func (r *DataTablesRepo) ListColumns(ctx context.Context, tableName string) ([]model.ColumnInfo, error) {
	fullName := physicalTableName(tableName)
	rows, err := r.db.Query(ctx,
		`SELECT column_name, data_type, is_nullable
		 FROM information_schema.columns
		 WHERE table_schema = 'public' AND table_name = $1
		 ORDER BY ordinal_position`,
		fullName,
	)
	if err != nil {
		return nil, fmt.Errorf("list columns: %w", err)
	}
	defer rows.Close()

	var cols []model.ColumnInfo
	for rows.Next() {
		var name, pgType, isNullable string
		if err := rows.Scan(&name, &pgType, &isNullable); err != nil {
			return nil, fmt.Errorf("list columns: scan: %w", err)
		}
		if reservedColumns[name] {
			continue
		}
		cols = append(cols, model.ColumnInfo{
			Name:     name,
			DataType: dataTypeForPGType(pgType),
			Nullable: isNullable == "YES",
		})
	}
	return cols, rows.Err()
}
