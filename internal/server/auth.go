package server

import (
	"context"
	"net/http"
	"strings"
	"todo_api/internal/util"
)

type contextKey string

var userIDKey contextKey = "userID"

func (s *Server) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			util.WriteJSON(w, http.StatusUnauthorized, "Missing Authorization token", nil)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			util.WriteJSON(w, http.StatusUnauthorized, "Invalid token format structure", nil)
			return
		}

		tokenString := parts[1]

		userUUID, err := util.ValidateToken(tokenString)
		if err != nil {
			util.WriteJSON(w, http.StatusUnauthorized, "Invalid or expired token", nil)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userUUID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
