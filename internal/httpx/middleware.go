package httpx

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/Fuwad13/snipr/internal/auth"
	"github.com/Fuwad13/snipr/internal/jsonx"
	"github.com/Fuwad13/snipr/internal/ratelimiter"
	"github.com/go-chi/chi/v5/middleware"
)

type contextKey string

const userContextKey contextKey = "user"

func UserFromContext(ctx context.Context) (auth.AuthenticatedUser, bool) {
	user, ok := ctx.Value(userContextKey).(auth.AuthenticatedUser)
	return user, ok
}

func JWTAuthMiddleware(authsvc *auth.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: missing Authorization header")
				return
			}

			authenticatedUser, ok := authenticateHeader(r, w, authsvc, authHeader)
			if !ok {
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, authenticatedUser)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalJWTAuthMiddleware authenticates the user if an Authorization header is present,
// and proceeds without a user in context when the header is absent.
func OptionalJWTAuthMiddleware(authsvc *auth.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				next.ServeHTTP(w, r)
				return
			}

			authenticatedUser, ok := authenticateHeader(r, w, authsvc, authHeader)
			if !ok {
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, authenticatedUser)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func authenticateHeader(r *http.Request, w http.ResponseWriter, authsvc *auth.AuthService, authHeader string) (auth.AuthenticatedUser, bool) {
	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: invalid Authorization header")
		return auth.AuthenticatedUser{}, false
	}

	authenticatedUser, err := authsvc.AuthenticateToken(r.Context(), parts[1])
	if err != nil {
		writeAuthError(w, r, err)
		return auth.AuthenticatedUser{}, false
	}

	return authenticatedUser, true
}

func writeAuthError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalidToken):
		_ = jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: invalid token")
	case errors.Is(err, auth.ErrInvalidTokenClaims):
		_ = jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: invalid token claims")
	case errors.Is(err, auth.ErrInvalidTokenUserID):
		_ = jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: invalid user ID")
	case errors.Is(err, auth.ErrUserNotFound):
		_ = jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: user not found")
	default:
		log.Printf("authentication failed: request_id=%s error=%v", middleware.GetReqID(r.Context()), err)
		_ = jsonx.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}

func RateLimiterMiddleware(rl ratelimiter.RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if rl != nil {
				if allow, retryAfter := rl.Allow(middleware.GetClientIP(r.Context())); !allow {
					w.Header().Set("Retry-After", retryAfter.String())
					_ = jsonx.WriteError(w, http.StatusTooManyRequests, "Too many requests")
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
