package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// normaliseValue converts types that don't marshal cleanly to JSON-friendly equivalents.
// pgx returns UUID columns as [16]byte; convert those to formatted UUID strings.
func normaliseValue(v any) any {
	if b, ok := v.([16]byte); ok {
		return uuid.UUID(b).String()
	}
	return v
}

// DataRecordsRepo handles DML operations on user-managed dynamic tables.
type DataRecordsRepo struct {
	db *pgxpool.Pool
}

func NewDataRecordsRepo(db *pgxpool.Pool) *DataRecordsRepo {
	return &DataRecordsRepo{db: db}
}

// CountRows returns the number of rows in the physical table.
func (r *DataRecordsRepo) CountRows(ctx context.Context, tableName string) (int64, error) {
	tableIdent := pgx.Identifier{physicalTableName(tableName)}.Sanitize()
	var count int64
	err := r.db.QueryRow(ctx, fmt.Sprintf("SELECT COUNT(*) FROM %s", tableIdent)).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count rows: %w", err)
	}
	return count, nil
}

// InsertRow inserts a new row or upserts if the "id" key is present in values.
// All column names in values are validated. Returns the row's integer id.
func (r *DataRecordsRepo) InsertRow(ctx context.Context, tableName string, values map[string]any) (int64, error) {
	for col := range values {
		if col == "id" {
			continue
		}
		if !validColumnName(col) {
			return 0, fmt.Errorf("invalid column name: %q", col)
		}
	}

	tableIdent := pgx.Identifier{physicalTableName(tableName)}.Sanitize()
	idIdent := pgx.Identifier{"id"}.Sanitize()

	// Build column/placeholder lists from data values excluding "id".
	cols := make([]string, 0, len(values))
	args := make([]any, 0, len(values))
	for col, val := range values {
		if col == "id" {
			continue
		}
		cols = append(cols, pgx.Identifier{col}.Sanitize())
		args = append(args, val)
	}

	var query string
	rawID, hasID := values["id"]
	if hasID {
		// Upsert: caller supplied an explicit id.
		idArg := len(args) + 1
		args = append(args, rawID)

		allCols := append([]string{idIdent}, cols...)
		allCols = append(allCols, pgx.Identifier{"created_at"}.Sanitize(), pgx.Identifier{"updated_at"}.Sanitize())

		placeholders := make([]string, 0, len(allCols))
		placeholders = append(placeholders, fmt.Sprintf("$%d", idArg))
		for i := range cols {
			placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
		}
		placeholders = append(placeholders, "NOW()", "NOW()")

		var setClauses []string
		for i, col := range cols {
			setClauses = append(setClauses, fmt.Sprintf("%s = $%d", col, i+1))
		}
		setClauses = append(setClauses, fmt.Sprintf("%s = NOW()", pgx.Identifier{"updated_at"}.Sanitize()))

		query = fmt.Sprintf(
			`INSERT INTO %s (%s) VALUES (%s) ON CONFLICT (%s) DO UPDATE SET %s RETURNING %s`,
			tableIdent,
			strings.Join(allCols, ", "),
			strings.Join(placeholders, ", "),
			idIdent,
			strings.Join(setClauses, ", "),
			idIdent,
		)
	} else if len(cols) == 0 {
		query = fmt.Sprintf(`INSERT INTO %s DEFAULT VALUES RETURNING %s`, tableIdent, idIdent)
	} else {
		allCols := append(cols, pgx.Identifier{"created_at"}.Sanitize(), pgx.Identifier{"updated_at"}.Sanitize())
		placeholders := make([]string, len(cols))
		for i := range cols {
			placeholders[i] = fmt.Sprintf("$%d", i+1)
		}
		allPlaceholders := append(placeholders, "NOW()", "NOW()")
		query = fmt.Sprintf(
			`INSERT INTO %s (%s) VALUES (%s) RETURNING %s`,
			tableIdent,
			strings.Join(allCols, ", "),
			strings.Join(allPlaceholders, ", "),
			idIdent,
		)
	}

	var id int64
	if err := r.db.QueryRow(ctx, query, args...).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert row: %w", err)
	}
	return id, nil
}

// ListRowsOptions configures a ListRows query.
type ListRowsOptions struct {
	Filters map[string]any
	Limit   int
	Offset  int
}

// ListRows returns rows from the physical table, applying equality filters and pagination.
func (r *DataRecordsRepo) ListRows(ctx context.Context, tableName string, opts ListRowsOptions) ([]map[string]any, error) {
	// Clamp limit.
	limit := opts.Limit
	if limit <= 0 {
		limit = 100
	}
	if limit > 1000 {
		limit = 1000
	}
	offset := opts.Offset
	if offset < 0 {
		offset = 0
	}

	tableIdent := pgx.Identifier{physicalTableName(tableName)}.Sanitize()

	args := make([]any, 0)
	whereClauses := make([]string, 0)

	for col, val := range opts.Filters {
		if !validColumnName(col) {
			return nil, fmt.Errorf("invalid filter column name: %q", col)
		}
		args = append(args, val)
		whereClauses = append(whereClauses, fmt.Sprintf("%s = $%d", pgx.Identifier{col}.Sanitize(), len(args)))
	}

	query := fmt.Sprintf("SELECT * FROM %s", tableIdent)
	if len(whereClauses) > 0 {
		query += " WHERE " + strings.Join(whereClauses, " AND ")
	}
	// Use parameterized limit and offset.
	args = append(args, limit)
	args = append(args, offset)
	query += fmt.Sprintf(" ORDER BY created_at LIMIT $%d OFFSET $%d", len(args)-1, len(args))

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list rows: %w", err)
	}
	defer rows.Close()

	var result []map[string]any
	for rows.Next() {
		values, err := rows.Values()
		if err != nil {
			return nil, fmt.Errorf("list rows: read values: %w", err)
		}
		fields := rows.FieldDescriptions()
		row := make(map[string]any, len(fields))
		for i, fd := range fields {
			row[string(fd.Name)] = normaliseValue(values[i])
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// UpdateRow updates the specified columns for a given row ID and sets updated_at.
// Returns pgx.ErrNoRows if the row does not exist.
func (r *DataRecordsRepo) UpdateRow(ctx context.Context, tableName string, rowID int64, values map[string]any) error {
	if len(values) == 0 {
		return fmt.Errorf("no columns to update")
	}

	for col := range values {
		if !validColumnName(col) {
			return fmt.Errorf("invalid column name: %q", col)
		}
		if reservedColumns[col] {
			return fmt.Errorf("column %q is reserved and cannot be updated", col)
		}
	}

	tableIdent := pgx.Identifier{physicalTableName(tableName)}.Sanitize()

	setClauses := make([]string, 0, len(values)+1)
	args := make([]any, 0, len(values)+1)

	for col, val := range values {
		args = append(args, val)
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", pgx.Identifier{col}.Sanitize(), len(args)))
	}
	setClauses = append(setClauses, fmt.Sprintf("%s = NOW()", pgx.Identifier{"updated_at"}.Sanitize()))

	args = append(args, rowID)
	idIdx := len(args)

	query := fmt.Sprintf(
		"UPDATE %s SET %s WHERE %s = $%d",
		tableIdent,
		strings.Join(setClauses, ", "),
		pgx.Identifier{"id"}.Sanitize(),
		idIdx,
	)

	tag, err := r.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("update row: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("update row: %w", pgx.ErrNoRows)
	}
	return nil
}

// DeleteRow deletes a row by its integer id.
// Returns pgx.ErrNoRows if the row does not exist.
func (r *DataRecordsRepo) DeleteRow(ctx context.Context, tableName string, rowID int64) error {
	tableIdent := pgx.Identifier{physicalTableName(tableName)}.Sanitize()
	query := fmt.Sprintf("DELETE FROM %s WHERE %s = $1", tableIdent, pgx.Identifier{"id"}.Sanitize())
	tag, err := r.db.Exec(ctx, query, rowID)
	if err != nil {
		return fmt.Errorf("delete row: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("delete row: %w", pgx.ErrNoRows)
	}
	return nil
}

// BulkDeleteRows deletes multiple rows by their integer ids in a single query.
// Silently succeeds if none of the ids exist.
func (r *DataRecordsRepo) BulkDeleteRows(ctx context.Context, tableName string, ids []int64) error {
	tableIdent := pgx.Identifier{physicalTableName(tableName)}.Sanitize()
	query := fmt.Sprintf("DELETE FROM %s WHERE %s = ANY($1)", tableIdent, pgx.Identifier{"id"}.Sanitize())
	_, err := r.db.Exec(ctx, query, ids)
	if err != nil {
		return fmt.Errorf("bulk delete rows: %w", err)
	}
	return nil
}
