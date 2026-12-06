package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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

// AuthenticateToken validates a JWT and loads its user. It returns one of
// ErrInvalidToken, ErrInvalidTokenClaims, ErrInvalidTokenUserID or
// ErrUserNotFound when the token should be rejected, or another error if the
// user lookup itself failed.
func (s *AuthService) AuthenticateToken(ctx context.Context, token string) (AuthenticatedUser, error) {
	jwtToken, err := s.jwtAuth.ValidateToken(token)
	if err != nil {
		return AuthenticatedUser{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}

	claims, ok := jwtToken.Claims.(jwt.MapClaims)
	if !ok {
		return AuthenticatedUser{}, ErrInvalidTokenClaims
	}

	subStr, ok := claims["sub"].(string)
	if !ok {
		return AuthenticatedUser{}, ErrInvalidTokenUserID
	}

	userID, err := uuid.Parse(subStr)
	if err != nil {
		return AuthenticatedUser{}, ErrInvalidTokenUserID
	}

	user, err := s.GetUserByID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return AuthenticatedUser{}, ErrUserNotFound
	}
	if err != nil {
		return AuthenticatedUser{}, fmt.Errorf("load user %s: %w", userID, err)
	}
	return AuthenticatedUser{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
	}, nil
}
