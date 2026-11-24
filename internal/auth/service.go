package auth

import (
	"context"
	"net/http"

	repo "github.com/Fuwad13/snip/internal/db/postgresql/sqlc"
	"github.com/Fuwad13/snip/internal/jsonx"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type AuthService struct {
	repo    *authRepository
	jwtAuth *JWTAuthenticator
}

func NewAuthService(repo *authRepository, jwtAuth *JWTAuthenticator) *AuthService {
	return &AuthService{repo: repo, jwtAuth: jwtAuth}
}

func (s *AuthService) GetUserByID(ctx context.Context, id uuid.UUID) (repo.User, error) {
	return s.repo.q.GetUserByID(ctx, id)
}

func (s *AuthService) AuthenticateToken(ctx context.Context, token string, w http.ResponseWriter) (AuthenticatedUser, error) {
	jwtToken, err := s.jwtAuth.ValidateToken(token)
	if err != nil {
		jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: invalid token")
		return AuthenticatedUser{}, err
	}

	claims, ok := jwtToken.Claims.(jwt.MapClaims)
	if !ok {
		jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: invalid token claims")
		return AuthenticatedUser{}, err
	}

	subStr, ok := claims["sub"].(string)
	if !ok {
		jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: invalid user ID")
		return AuthenticatedUser{}, err
	}

	userID, err := uuid.Parse(subStr)
	if err != nil {
		jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: invalid user ID")
		return AuthenticatedUser{}, err
	}
	user, err := s.GetUserByID(ctx, userID)
	if err != nil {
		jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: user not found")
		return AuthenticatedUser{}, err
	}
	return AuthenticatedUser{
		ID:       user.ID,
		Username: user.Username,
		FullName: user.FullName,
		Email:    user.Email,
	}, nil
}
