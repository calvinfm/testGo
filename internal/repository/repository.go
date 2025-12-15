package repository

import (
	"context"

	"testGo/internal/models"
)

type ItemRepository interface {
	Create(ctx context.Context, name string) (models.Item, error)
	List(ctx context.Context) ([]models.Item, error)
	EnsureSchema(ctx context.Context) error
}
