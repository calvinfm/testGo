package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"testGo/internal/models"
)

type ItemRepository struct {
	db *sql.DB
}

func NewItemRepository(db *sql.DB) *ItemRepository {
	return &ItemRepository{db: db}
}

func (r *ItemRepository) EnsureSchema(ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `
	CREATE TABLE IF NOT EXISTS items (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`)
	return err
}

func (r *ItemRepository) Create(ctx context.Context, name string) (models.Item, error) {
	var item models.Item
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO items (name) VALUES ($1) RETURNING id, name, created_at`,
		name).
		Scan(&item.ID, &item.Name, &item.CreatedAt)
	if err != nil {
		return models.Item{}, fmt.Errorf("insert item: %w", err)
	}
	return item, nil
}

func (r *ItemRepository) List(ctx context.Context) ([]models.Item, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, created_at FROM items ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("query items: %w", err)
	}
	defer rows.Close()

	var items []models.Item
	for rows.Next() {
		var it models.Item
		if err := rows.Scan(&it.ID, &it.Name, &it.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan item: %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

// Ensure the interface is satisfied.
var _ interface {
	EnsureSchema(context.Context) error
	Create(context.Context, string) (models.Item, error)
	List(context.Context) ([]models.Item, error)
} = (*ItemRepository)(nil)
