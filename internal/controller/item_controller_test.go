package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"

	"testGo/internal/models"
	"testGo/internal/usecase"
)

type stubUsecase struct {
	createFn func(ctx context.Context, name string) (models.Item, error)
	listFn   func(ctx context.Context) ([]models.Item, error)
}

func (s stubUsecase) CreateItem(ctx context.Context, name string) (models.Item, error) {
	return s.createFn(ctx, name)
}

func (s stubUsecase) ListItems(ctx context.Context) ([]models.Item, error) {
	return s.listFn(ctx)
}

func TestCreateItemHandler(t *testing.T) {
	now := time.Now()
	u := stubUsecase{
		createFn: func(ctx context.Context, name string) (models.Item, error) {
			return models.Item{ID: 1, Name: name, CreatedAt: now}, nil
		},
		listFn: func(ctx context.Context) ([]models.Item, error) {
			return nil, nil
		},
	}
	ctrl := NewItemController(u)

	body, _ := json.Marshal(map[string]string{"name": "new item"})
	req := httptest.NewRequest(http.MethodPost, "/items", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	router := mux.NewRouter()
	ctrl.RegisterRoutes(router)
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)

	var resp models.Item
	assert.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	assert.Equal(t, int64(1), resp.ID)
	assert.Equal(t, "new item", resp.Name)
}

func TestListItemsHandler(t *testing.T) {
	items := []models.Item{
		{ID: 1, Name: "a"},
		{ID: 2, Name: "b"},
	}
	u := stubUsecase{
		createFn: func(ctx context.Context, name string) (models.Item, error) {
			return models.Item{}, nil
		},
		listFn: func(ctx context.Context) ([]models.Item, error) {
			return items, nil
		},
	}
	ctrl := NewItemController(u)
	req := httptest.NewRequest(http.MethodGet, "/items", nil)
	rec := httptest.NewRecorder()

	router := mux.NewRouter()
	ctrl.RegisterRoutes(router)
	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp []models.Item
	assert.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	assert.Len(t, resp, 2)
	assert.Equal(t, items[1].Name, resp[1].Name)
}

var _ usecase.ItemUsecase = (*stubUsecase)(nil)
