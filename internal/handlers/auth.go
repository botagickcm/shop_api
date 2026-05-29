package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"new_crud/internal/auth"
	"new_crud/internal/models"
	"new_crud/internal/storage"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
	Storage storage.Storage
}

func NewAuthHandler(storage storage.Storage) *AuthHandler {
	return &AuthHandler{
		Storage: storage,
	}
}
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method is not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req models.RegisterRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid json request", http.StatusBadRequest)
		return

	}
	defer r.Body.Close()
	if req.Email == "" {
		http.Error(w, "no email", http.StatusBadRequest)
		return
	}
	if req.Password == "" {
		http.Error(w, "no password", http.StatusBadRequest)
		return
	}
	if req.Name == "" {
		http.Error(w, "no name", http.StatusBadRequest)
		return
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "failed to hash password", http.StatusInternalServerError)
		return

	}

	user := models.User{
		ID:           fmt.Sprintf("%d", time.Now().UnixNano()),
		Email:        req.Email,
		Name:         req.Name,
		Surname:      req.Surname,
		PasswordHash: string(hashedPassword),
		Role:         "user",
		Phone:        req.Phone,
		IsActive:     true,
		Created_at:   time.Now(),
		Updated_at:   time.Now(),
	}
	_, err = h.Storage.CreateUser(user)
	if err != nil {
		http.Error(w, "failed to create user", http.StatusInternalServerError)
		return

	}
	token, err := auth.GenerateToken(user.ID, user.Email, user.Name)
	if err != nil {
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return

	}
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"token": token,
		"user":  user,
	})

}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method is not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Email    string `json:"user_email"`
		Password string `json:"user_password"`
	}
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "no correct data for login", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	if req.Password == "" {
		http.Error(w, "no password", http.StatusBadRequest)
		return
	}

	if req.Email == "" {
		http.Error(w, "no email", http.StatusBadRequest)
		return
	}

	user, err := h.Storage.GetUserByEmail(req.Email)
	if err != nil {
		http.Error(w, "no such email user found", http.StatusBadRequest)
		return
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		http.Error(w, "not correct password", http.StatusBadRequest)
		return
	}
	token, err := auth.GenerateToken(user.ID, user.Email, user.Name)
	if err != nil {
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Header:", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"token": token,
		"user":  user,
	})

}
