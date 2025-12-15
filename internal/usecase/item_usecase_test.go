package usecase

import (
	"context"
	"errors"
	"testing"

	"testGo/internal/models"
)

type fakeRepo struct {
	createdNames []string
	items        []models.Item
	createErr    error
}

func (f *fakeRepo) Create(ctx context.Context, name string) (models.Item, error) {
	if f.createErr != nil {
		return models.Item{}, f.createErr
	}
	f.createdNames = append(f.createdNames, name)
	item := models.Item{ID: int64(len(f.createdNames)), Name: name}
	f.items = append(f.items, item)
	return item, nil
}

func (f *fakeRepo) List(ctx context.Context) ([]models.Item, error) {
	return f.items, nil
}

func (f *fakeRepo) EnsureSchema(ctx context.Context) error { return nil }

func TestCreateItemTrimsAndValidates(t *testing.T) {
	repo := &fakeRepo{}
	uc := NewItemUsecase(repo)

	if _, err := uc.CreateItem(context.Background(), "   "); err == nil {
		t.Fatal("expected validation error")
	}

	item, err := uc.CreateItem(context.Background(), "  hello  ")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if item.Name != "hello" {
		t.Fatalf("expected trimmed name, got %q", item.Name)
	}
	if repo.createdNames[0] != "hello" {
		t.Fatalf("repository did not receive trimmed name")
	}
}

func TestCreateItemPropagatesError(t *testing.T) {
	repo := &fakeRepo{createErr: errors.New("db down")}
	uc := NewItemUsecase(repo)

	if _, err := uc.CreateItem(context.Background(), "demo"); err == nil {
		t.Fatal("expected error")
	}
}
