package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/avalarin/vibify/internal/model"
)

type APIRepo struct {
	db *pgxpool.Pool
}

func NewAPIRepo(db *pgxpool.Pool) *APIRepo {
	return &APIRepo{db: db}
}

func scanAPI(row interface {
	Scan(dest ...any) error
}) (*model.UserAPI, error) {
	api := &model.UserAPI{}
	var headersJSON []byte
	err := row.Scan(&api.ID, &api.UserID, &api.Name, &api.Description, &api.Method, &api.URL, &headersJSON, &api.CreatedAt)
	if err != nil {
		return nil, err
	}
	api.Headers = make(map[string]string)
	if len(headersJSON) > 0 {
		if err := json.Unmarshal(headersJSON, &api.Headers); err != nil {
			return nil, fmt.Errorf("unmarshal headers: %w", err)
		}
	}
	return api, nil
}

func marshalHeaders(headers map[string]string) ([]byte, error) {
	b, err := json.Marshal(headers)
	if err != nil {
		return nil, fmt.Errorf("marshal headers: %w", err)
	}
	return b, nil
}

func (r *APIRepo) Create(ctx context.Context, userID uuid.UUID, name, description, method, url string, headers map[string]string) (*model.UserAPI, error) {
	headersJSON, err := marshalHeaders(headers)
	if err != nil {
		return nil, err
	}
	row := r.db.QueryRow(ctx,
		`INSERT INTO user_apis (user_id, name, description, method, url, headers)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, user_id, name, description, method, url, headers, created_at`,
		userID, name, description, method, url, headersJSON,
	)
	api, err := scanAPI(row)
	if err != nil {
		return nil, fmt.Errorf("create api: %w", err)
	}
	return api, nil
}

func (r *APIRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.UserAPI, error) {
	row := r.db.QueryRow(ctx,
		`SELECT id, user_id, name, description, method, url, headers, created_at FROM user_apis WHERE id = $1`,
		id,
	)
	api, err := scanAPI(row)
	if err != nil {
		return nil, fmt.Errorf("find api by id: %w", err)
	}
	return api, nil
}

func (r *APIRepo) ListByUser(ctx context.Context, userID uuid.UUID) ([]*model.UserAPI, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, name, description, method, url, headers, created_at FROM user_apis WHERE user_id = $1 ORDER BY created_at`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list apis by user: %w", err)
	}
	defer rows.Close()

	var apis []*model.UserAPI
	for rows.Next() {
		api, err := scanAPI(rows)
		if err != nil {
			return nil, fmt.Errorf("scan api: %w", err)
		}
		apis = append(apis, api)
	}
	return apis, rows.Err()
}

func (r *APIRepo) Update(ctx context.Context, id, userID uuid.UUID, name, description, method, url string, headers map[string]string) (*model.UserAPI, error) {
	headersJSON, err := marshalHeaders(headers)
	if err != nil {
		return nil, err
	}
	row := r.db.QueryRow(ctx,
		`UPDATE user_apis SET name=$3, description=$4, method=$5, url=$6, headers=$7
		 WHERE id=$1 AND user_id=$2
		 RETURNING id, user_id, name, description, method, url, headers, created_at`,
		id, userID, name, description, method, url, headersJSON,
	)
	api, err := scanAPI(row)
	if err != nil {
		return nil, fmt.Errorf("update api: %w", err)
	}
	return api, nil
}

func (r *APIRepo) Delete(ctx context.Context, id, userID uuid.UUID) error {
	tag, err := r.db.Exec(ctx,
		`DELETE FROM user_apis WHERE id=$1 AND user_id=$2`,
		id, userID,
	)
	if err != nil {
		return fmt.Errorf("delete api: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("delete api: %w", pgx.ErrNoRows)
	}
	return nil
}
