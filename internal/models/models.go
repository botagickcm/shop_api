package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Item struct {
	ID    string  `json:"product_id"`
	Name  string  `json:"product_name"`
	Price float64 `json:"product_price"`
}
type ItemQueryParams struct {
	Search string
	Min    float64
	Max    float64
	Sort   string
	Order  string
	Page   int
	Limit  int
}

type User struct {
	ID           string `json:"user_id"`
	Email        string `json:"user_email"`
	Name         string `json:"user_name"`
	Surname      string `json:"user_surname"`
	Phone        string `json:"user_phone,omitempty"`
	Role         string `json:"user_role"`
	IsActive     bool   `json:"user_is_active"`
	PasswordHash string `json:"-"`

	Created_at time.Time `json:"created_at"`
	Updated_at time.Time `json:"updated_at"`
}

type RegisterRequest struct {
	Name     string `json:"user_name"`
	Surname  string `json:"user_surname"`
	Email    string `json:"user_email"`
	Password string `json:"user_password"`
	Phone    string `json:"user_phone"`
}
type Claims struct {
	Name  string `json:"user_name"`
	Email string `json:"user_email"`
	jwt.RegisteredClaims
}
