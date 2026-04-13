package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/avalarin/vibify/internal/model"
)

type FileRepo struct {
	db *pgxpool.Pool
}

func NewFileRepo(db *pgxpool.Pool) *FileRepo {
	return &FileRepo{db: db}
}

func (r *FileRepo) FindByProjectAndFilename(ctx context.Context, projectID uuid.UUID, filename string) (*model.ProjectFile, error) {
	f := &model.ProjectFile{}
	err := r.db.QueryRow(ctx,
		`SELECT id, project_id, filename, content, content_type, updated_at FROM project_files WHERE project_id = $1 AND filename = $2`,
		projectID, filename,
	).Scan(&f.ID, &f.ProjectID, &f.Filename, &f.Content, &f.ContentType, &f.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("find file by project and filename: %w", err)
	}
	return f, nil
}

func (r *FileRepo) Upsert(ctx context.Context, projectID uuid.UUID, filename, content string, contentType string) (*model.ProjectFile, error) {
	f := &model.ProjectFile{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO project_files (project_id, filename, content, content_type, updated_at)
		 VALUES ($1, $2, $3, $4, NOW())
		 ON CONFLICT (project_id, filename) DO UPDATE
		 SET content = EXCLUDED.content, content_type = EXCLUDED.content_type, updated_at = NOW()
		 RETURNING id, project_id, filename, content, content_type, updated_at`,
		projectID, filename, []byte(content), contentType,
	).Scan(&f.ID, &f.ProjectID, &f.Filename, &f.Content, &f.ContentType, &f.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("upsert file: %w", err)
	}
	return f, nil
}
