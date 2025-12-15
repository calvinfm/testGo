package usecase

import (
	"context"
	"errors"
	"strings"

	"testGo/internal/models"
	"testGo/internal/repository"
)

type ItemUsecase interface {
	CreateItem(ctx context.Context, name string) (models.Item, error)
	ListItems(ctx context.Context) ([]models.Item, error)
}

type itemUsecase struct {
	repo repository.ItemRepository
}

func NewItemUsecase(repo repository.ItemRepository) ItemUsecase {
	return &itemUsecase{repo: repo}
}

func (u *itemUsecase) CreateItem(ctx context.Context, name string) (models.Item, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return models.Item{}, errors.New("name is required")
	}
	return u.repo.Create(ctx, trimmed)
}

func (u *itemUsecase) ListItems(ctx context.Context) ([]models.Item, error) {
	return u.repo.List(ctx)
}
