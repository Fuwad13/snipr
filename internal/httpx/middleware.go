package httpx

import (
	"context"
	"net/http"
	"strings"

	"github.com/Fuwad13/snip/internal/auth"
	"github.com/Fuwad13/snip/internal/jsonx"
)

func JWTAuthMiddleware(authsvc *auth.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: missing Authorization header")
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: invalid Authorization header")
				return
			}

			token := parts[1]

			authenticatedUser, err := authsvc.AuthenticateToken(r.Context(), token, w)
			if err != nil {
				return
			}

			ctx := r.Context()
			ctx = context.WithValue(r.Context(), "user", authenticatedUser)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
