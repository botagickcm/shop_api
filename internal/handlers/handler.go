package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"new_crud/internal/middleware"
	"new_crud/internal/models"
	"new_crud/internal/storage"
	"strconv"
	"strings"
	"time"
)

type ItemHandler struct {
	Storage storage.Storage
}

func NewItemHandlerWithStorage(storage storage.Storage) *ItemHandler {
	return &ItemHandler{
		Storage: storage,
	}

}

func (h *ItemHandler) CreateItem(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Method is not allowed", http.StatusMethodNotAllowed)
		return
	}
	var item models.Item
	err := json.NewDecoder(r.Body).Decode(&item)
	if err != nil {
		http.Error(w, "Invalid json", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	item.ID = fmt.Sprintf("%d", time.Now().UnixNano())
	_, err = h.Storage.CreateItem(item)
	if err != nil {
		http.Error(w, "failed while creating an item", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(item)

}

func (h *ItemHandler) GetAllWithFilters(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	log.Printf("User %s requested items", userID)
	if r.Method != http.MethodGet {
		http.Error(w, "Method is not allowed", http.StatusMethodNotAllowed)
		return
	}
	params := models.ItemQueryParams{
		Search: r.URL.Query().Get("search"),
		Sort:   r.URL.Query().Get("sort"),
		Order:  r.URL.Query().Get("order"),
		Limit:  10,
		Page:   1,
	}
	if minStr := r.URL.Query().Get("min"); minStr != "" {
		min, err := strconv.ParseFloat(minStr, 64)
		if err == nil {
			params.Min = min
		}
	}
	if maxStr := r.URL.Query().Get("max"); maxStr != "" {
		max, err := strconv.ParseFloat(maxStr, 64)
		if err == nil {
			params.Max = max
		}
	}
	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		page, err := strconv.Atoi(pageStr)
		if err == nil && page > 0 {
			params.Page = page
		}
	}
	if limitStr := r.URL.Query().Get("limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err == nil && limit > 0 && limit <= 100 {
			params.Limit = limit
		}
	}

	items, total, err := h.Storage.GetAllWithFilters(params)
	if err != nil {
		log.Printf("ERROR in GetAllWithFilters: %v", err)
		http.Error(w, "Failed to get items", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"items": items,
		"pagination": map[string]interface{}{
			"page":  params.Page,
			"limit": params.Limit,
			"total": total,
			"pages": (total + params.Limit - 1) / params.Limit,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

}
func (h *ItemHandler) GetItemByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method is not allowed", http.StatusMethodNotAllowed)
		return
	}
	path := r.URL.Path
	id := strings.TrimPrefix(path, "/items/")
	if id == "" {
		http.Error(w, "no id", http.StatusBadRequest)
		return
	}

	item, err := h.Storage.GetItemByID(id)

	if err != nil {
		http.Error(w, "no such item", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(item)

}
func (h *ItemHandler) UpdateItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "not allowed method", http.StatusBadRequest)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/items/")
	if id == "" {
		http.Error(w, "no id", http.StatusBadRequest)
		return
	}
	var updatedItem models.Item
	err := json.NewDecoder(r.Body).Decode(&updatedItem)
	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	defer r.Body.Close()

	err = h.Storage.UpdateItem(id, updatedItem)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	updatedItem.ID = id

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(updatedItem)

}
func (h *ItemHandler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "not allowed method", http.StatusBadRequest)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/items/")
	if id == "" {
		http.Error(w, "no id", http.StatusBadRequest)
		return
	}

	err := h.Storage.DeleteItem(id)
	if err != nil {
		http.Error(w, "no such item", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
