package workspace

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, name string) (Workspace, error) {
	const query = `
		INSERT INTO workspaces (name)
		VALUES ($1)
		RETURNING id, name, created_at`

	var w Workspace

	if err := r.pool.QueryRow(ctx, query, name).Scan(&w.ID, &w.Name, &w.CreatedAt); err != nil {
		return Workspace{}, fmt.Errorf("insert workspace: %w", err)
	}
	return w, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (Workspace, error) {
	const query = `
		SELECT id, name, created_at
		FROM workspaces
		WHERE id = $1`

	var w Workspace

	err := r.pool.QueryRow(ctx, query, id).Scan(&w.ID, &w.Name, &w.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Workspace{}, ErrNotFound
	}
	if err != nil {
		return Workspace{}, fmt.Errorf("select workspace by id: %w", err)
	}

	return w, nil
}
