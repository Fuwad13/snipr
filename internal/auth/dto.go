package auth

import (
	"github.com/google/uuid"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
)

type AuthenticatedUser struct {
	ID       uuid.UUID
	Username string
	Email    string
}

type signUpUserPayload struct {
	Username string `json:"username" validate:"required,alphanum,min=3,max=30"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=50"`
}

type signUpUserResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Token    string `json:"token"`
}

func toSignUpUserResponse(u repo.CreateUserRow, token string) signUpUserResponse {
	return signUpUserResponse{
		ID:       u.ID.String(),
		Username: u.Username,
		Email:    u.Email,
		Token:    token,
	}
}

type signInUserPayload struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=50"`
}

type signInUserResponse struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Token    string `json:"token"`
}

func toSignInUserResponse(u repo.User, token string) signInUserResponse {
	return signInUserResponse{
		ID:       u.ID.String(),
		Username: u.Username,
		Email:    u.Email,
		Token:    token,
	}
}
