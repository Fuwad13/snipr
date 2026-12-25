package httpx

import (
	"context"
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/Fuwad13/snipr/internal/auth"
	"github.com/Fuwad13/snipr/internal/jsonx"
	"github.com/Fuwad13/snipr/internal/ratelimiter"
	"github.com/go-chi/chi/v5/middleware"
)

type contextKey string

const (
	userContextKey     contextKey = "user"
	locationContextKey contextKey = "location"
)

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

const (
	// ProxySecretHeader carries the shared secret proving a request came from the trusted frontend.
	ProxySecretHeader = "X-Proxy-Secret"
	// ClientIPHeader carries the real visitor IP, set by the trusted frontend.
	ClientIPHeader = "X-Client-IP"
	// ClientCountryHeader, ClientRegionHeader and ClientCityHeader carry the visitor's
	// location, set by the trusted frontend. The city may be percent-encoded.
	ClientCountryHeader = "X-Client-Country"
	ClientRegionHeader  = "X-Client-Region"
	ClientCityHeader    = "X-Client-City"
)

// Location is where a visitor is, as far as the trusted frontend knows. Fields may be empty.
type Location struct {
	CountryCode string
	Region      string
	City        string
}

func LocationFromContext(ctx context.Context) Location {
	loc, _ := ctx.Value(locationContextKey).(Location)
	return loc
}

func locationFromHeaders(h http.Header) Location {
	city := h.Get(ClientCityHeader)
	if decoded, err := url.PathUnescape(city); err == nil {
		city = decoded
	}
	return Location{
		CountryCode: h.Get(ClientCountryHeader),
		Region:      h.Get(ClientRegionHeader),
		City:        city,
	}
}

// ClientIP resolves the client IP for every request.
//
// If secret is non-empty and the request carries a matching ProxySecretHeader,
// the visitor IP and location are read from the client headers (set by the frontend server).
// Otherwise those headers are ignored and X-Forwarded-For is only honored from
// loopback peers (e.g. a reverse proxy on the same host).
func ClientIP(secret string) func(http.Handler) http.Handler {
	loopback := middleware.ClientIPFromXFF("127.0.0.1/32", "::1/128")
	fromHeader := middleware.ClientIPFromHeader(ClientIPHeader)
	return func(next http.Handler) http.Handler {
		fallback := loopback(next)
		trusted := fromHeader(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			got := r.Header.Get(ProxySecretHeader)
			if secret != "" && subtle.ConstantTimeCompare([]byte(got), []byte(secret)) == 1 {
				ctx := context.WithValue(r.Context(), locationContextKey, locationFromHeaders(r.Header))
				trusted.ServeHTTP(w, r.WithContext(ctx))
				return
			}
			fallback.ServeHTTP(w, r)
		})
	}
}
