package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"

	"testGo/internal/usecase"
)

type ItemController struct {
	usecase usecase.ItemUsecase
}

func NewItemController(u usecase.ItemUsecase) *ItemController {
	return &ItemController{usecase: u}
}

func (c *ItemController) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/items", c.handleCreateItem).Methods(http.MethodPost)
	r.HandleFunc("/items", c.handleListItems).Methods(http.MethodGet)
}

func (c *ItemController) handleCreateItem(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	item, err := c.usecase.CreateItem(ctx, body.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (c *ItemController) handleListItems(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	items, err := c.usecase.ListItems(ctx)
	if err != nil {
		http.Error(w, "unable to fetch items", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, items)
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
