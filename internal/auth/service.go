package auth

import (
	"context"
	"net/http"
	"strings"
	"time"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
	"github.com/Fuwad13/snipr/internal/jsonx"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo    *authRepository
	jwtAuth *JWTAuthenticator
}

func NewAuthService(repo *authRepository, jwtAuth *JWTAuthenticator) *AuthService {
	return &AuthService{repo: repo, jwtAuth: jwtAuth}
}

func (s *AuthService) SignUpUser(ctx context.Context, req signUpUserPayload) (repo.CreateUserRow, string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return repo.CreateUserRow{}, "", err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return repo.CreateUserRow{}, "", err
	}
	user, err := s.repo.createUser(ctx, repo.CreateUserParams{
		ID:           id,
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: pgtype.Text{Valid: true, String: string(hashedPassword)},
	})
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return repo.CreateUserRow{}, "", ErrDuplicateUser
		}
		return repo.CreateUserRow{}, "", err
	}

	claims := jwt.MapClaims{
		"sub": user.ID.String(),
		"aud": s.jwtAuth.aud,
		"iss": s.jwtAuth.iss,
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(s.jwtAuth.exp).Unix(),
	}

	token, err := s.jwtAuth.GenerateToken(claims)
	if err != nil {
		return repo.CreateUserRow{}, "", err
	}

	return user, token, nil
}

func (s *AuthService) SignInUser(ctx context.Context, req signInUserPayload) (repo.User, string, error) {
	user, err := s.repo.getUserForLoginByEmail(ctx, req.Email)
	if err != nil {
		return repo.User{}, "", ErrInvalidCredentials
	}
	if !user.PasswordHash.Valid {
		return repo.User{}, "", ErrNoPasswordSet
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash.String), []byte(req.Password)); err != nil {
		return repo.User{}, "", ErrInvalidCredentials
	}

	claims := jwt.MapClaims{
		"sub": user.ID.String(),
		"aud": s.jwtAuth.aud,
		"iss": s.jwtAuth.iss,
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(s.jwtAuth.exp).Unix(),
	}

	token, err := s.jwtAuth.GenerateToken(claims)
	if err != nil {
		return repo.User{}, "", err
	}

	return user, token, nil
}

func (s *AuthService) GetUserByID(ctx context.Context, id uuid.UUID) (repo.GetUserByIDRow, error) {
	return s.repo.getUserByID(ctx, id)
}

func (s *AuthService) AuthenticateToken(ctx context.Context, token string, w http.ResponseWriter) (AuthenticatedUser, error) {
	jwtToken, err := s.jwtAuth.ValidateToken(token)
	if err != nil {
		jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: invalid token")
		return AuthenticatedUser{}, err
	}

	claims, ok := jwtToken.Claims.(jwt.MapClaims)
	if !ok {
		_ = jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: invalid token claims")
		return AuthenticatedUser{}, err
	}

	subStr, ok := claims["sub"].(string)
	if !ok {
		_ = jsonx.WriteError(w, http.StatusUnauthorized, "Unauthorized: invalid user ID")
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
		Email:    user.Email,
	}, nil
}
