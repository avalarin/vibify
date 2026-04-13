package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/avalarin/vibify/internal/model"
)

type UserRepo struct {
	db *pgxpool.Pool
}

func NewUserRepo(db *pgxpool.Pool) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	u := &model.User{}
	err := r.db.QueryRow(ctx,
		`SELECT id, email, mcp_token, created_at FROM users WHERE email = $1`,
		email,
	).Scan(&u.ID, &u.Email, &u.MCPToken, &u.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}
	return u, nil
}

func (r *UserRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	u := &model.User{}
	err := r.db.QueryRow(ctx,
		`SELECT id, email, mcp_token, created_at FROM users WHERE id = $1`,
		id,
	).Scan(&u.ID, &u.Email, &u.MCPToken, &u.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("find user by id: %w", err)
	}
	return u, nil
}

func (r *UserRepo) FindByMCPToken(ctx context.Context, token uuid.UUID) (*model.User, error) {
	u := &model.User{}
	err := r.db.QueryRow(ctx,
		`SELECT id, email, mcp_token, created_at FROM users WHERE mcp_token = $1`,
		token,
	).Scan(&u.ID, &u.Email, &u.MCPToken, &u.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("find user by mcp token: %w", err)
	}
	return u, nil
}

func (r *UserRepo) Create(ctx context.Context, email string) (*model.User, error) {
	u := &model.User{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO users (email) VALUES ($1) RETURNING id, email, mcp_token, created_at`,
		email,
	).Scan(&u.ID, &u.Email, &u.MCPToken, &u.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}

func (r *UserRepo) CountUsers(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}
	return count, nil
}
