package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/avalarin/vibify/internal/model"
)

type ProjectRepo struct {
	db *pgxpool.Pool
}

func NewProjectRepo(db *pgxpool.Pool) *ProjectRepo {
	return &ProjectRepo{db: db}
}

func (r *ProjectRepo) FindByUserAndName(ctx context.Context, userID uuid.UUID, name string) (*model.Project, error) {
	p := &model.Project{}
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, name, public_id, created_at FROM projects WHERE user_id = $1 AND name = $2`,
		userID, name,
	).Scan(&p.ID, &p.UserID, &p.Name, &p.PublicID, &p.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("find project by user and name: %w", err)
	}
	return p, nil
}

func (r *ProjectRepo) FindByPublicID(ctx context.Context, publicID uuid.UUID) (*model.Project, error) {
	p := &model.Project{}
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, name, public_id, created_at FROM projects WHERE public_id = $1`,
		publicID,
	).Scan(&p.ID, &p.UserID, &p.Name, &p.PublicID, &p.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("find project by public id: %w", err)
	}
	return p, nil
}

func (r *ProjectRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]*model.Project, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, name, public_id, created_at FROM projects WHERE user_id = $1 ORDER BY created_at`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list projects by user: %w", err)
	}
	defer rows.Close()

	var projects []*model.Project
	for rows.Next() {
		p := &model.Project{}
		if err := rows.Scan(&p.ID, &p.UserID, &p.Name, &p.PublicID, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan project: %w", err)
		}
		projects = append(projects, p)
	}
	return projects, rows.Err()
}

func (r *ProjectRepo) Upsert(ctx context.Context, userID uuid.UUID, name string) (*model.Project, error) {
	p := &model.Project{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO projects (user_id, name) VALUES ($1, $2)
		 ON CONFLICT (user_id, name) DO UPDATE SET name = EXCLUDED.name
		 RETURNING id, user_id, name, public_id, created_at`,
		userID, name,
	).Scan(&p.ID, &p.UserID, &p.Name, &p.PublicID, &p.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("upsert project: %w", err)
	}
	return p, nil
}
