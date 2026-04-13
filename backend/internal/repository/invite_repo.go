package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/avalarin/vibify/internal/model"
)

type InviteRepo struct {
	db *pgxpool.Pool
}

func NewInviteRepo(db *pgxpool.Pool) *InviteRepo {
	return &InviteRepo{db: db}
}

func (r *InviteRepo) Create(ctx context.Context, createdBy uuid.UUID) (*model.Invite, error) {
	inv := &model.Invite{}
	err := r.db.QueryRow(ctx,
		`INSERT INTO invites (created_by) VALUES ($1) RETURNING token, created_by, used_at, created_at`,
		createdBy,
	).Scan(&inv.Token, &inv.CreatedBy, &inv.UsedAt, &inv.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create invite: %w", err)
	}
	return inv, nil
}

func (r *InviteRepo) FindUnused(ctx context.Context, token uuid.UUID) (*model.Invite, error) {
	inv := &model.Invite{}
	err := r.db.QueryRow(ctx,
		`SELECT token, created_by, used_at, created_at FROM invites WHERE token = $1 AND used_at IS NULL`,
		token,
	).Scan(&inv.Token, &inv.CreatedBy, &inv.UsedAt, &inv.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("find unused invite: %w", err)
	}
	return inv, nil
}

// ClaimInvite atomically marks the invite as used.
// Returns an error if the invite was already claimed or does not exist.
func (r *InviteRepo) ClaimInvite(ctx context.Context, token uuid.UUID) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE invites SET used_at = NOW() WHERE token = $1 AND used_at IS NULL`,
		token,
	)
	if err != nil {
		return fmt.Errorf("claim invite: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("invite not found or already used")
	}
	return nil
}
