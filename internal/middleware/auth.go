package middleware

import (
	"context"
	"net/http"
	"new_crud/internal/auth"
	"strings"
)

type contextKey string

const UserIDKey contextKey = "user_id"

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "no header", http.StatusUnauthorized)
			return
		}

		parts := strings.Split(authHeader, " ")
		if parts[0] != "Bearer" || len(parts) != 2 {
			http.Error(w, "use Bearer methos", http.StatusUnauthorized)
			return
		}
		tokenString := parts[1]
		claims, err := auth.ValidateToken(tokenString)
		if err != nil {
			http.Error(w, "Invalid or expired", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), UserIDKey, claims["user_id"])
		next(w, r.WithContext(ctx))

	}

}

func GetUserID(ctx context.Context) (string, bool) {
	UserId, ok := ctx.Value(UserIDKey).(string)
	return UserId, ok
}
