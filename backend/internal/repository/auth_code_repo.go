package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/avalarin/vibify/internal/model"
)

type AuthCodeRepo struct {
	db *pgxpool.Pool
}

func NewAuthCodeRepo(db *pgxpool.Pool) *AuthCodeRepo {
	return &AuthCodeRepo{db: db}
}

func (r *AuthCodeRepo) Create(ctx context.Context, email, code string, expiresAt time.Time) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO auth_codes (email, code, expires_at) VALUES ($1, $2, $3)`,
		email, code, expiresAt,
	)
	if err != nil {
		return fmt.Errorf("create auth code: %w", err)
	}
	return nil
}

func (r *AuthCodeRepo) FindValid(ctx context.Context, email, code string) (*model.AuthCode, error) {
	ac := &model.AuthCode{}
	err := r.db.QueryRow(ctx,
		`SELECT id, email, code, expires_at, used_at, created_at
		 FROM auth_codes
		 WHERE email = $1 AND code = $2 AND expires_at > NOW() AND used_at IS NULL`,
		email, code,
	).Scan(&ac.ID, &ac.Email, &ac.Code, &ac.ExpiresAt, &ac.UsedAt, &ac.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("find valid auth code: %w", err)
	}
	return ac, nil
}

func (r *AuthCodeRepo) MarkUsed(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		`UPDATE auth_codes SET used_at = NOW() WHERE id = $1`,
		id,
	)
	if err != nil {
		return fmt.Errorf("mark auth code used: %w", err)
	}
	return nil
}

func (r *AuthCodeRepo) DeleteExpired(ctx context.Context) error {
	_, err := r.db.Exec(ctx,
		`DELETE FROM auth_codes WHERE expires_at < NOW()`,
	)
	if err != nil {
		return fmt.Errorf("delete expired auth codes: %w", err)
	}
	return nil
}
