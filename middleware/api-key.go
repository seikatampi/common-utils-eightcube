package middleware

import (
	"context"
	"net/http"

	"github.com/gorilla/mux"
	"gitlab.nzminds.in/avrox-ai/backend/common-utils/domain"
)

type contextKey string

// Middleware to validate API key
func ApiKeyMiddleware(repo domain.Repository) mux.MiddlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiKey := r.Header.Get("x-apikey")
			if apiKey != "" {
				key, err := repo.GetByKey(apiKey)
				if err == nil && key.IsActive {
					ctx := context.WithValue(r.Context(), "apiKey", apiKey)
					ctx = context.WithValue(ctx, "jwtRequired", false)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
				http.Error(w, "Invalid API key", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), "jwtRequired", true)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
