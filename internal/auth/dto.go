package auth

import "github.com/google/uuid"

type AuthenticatedUser struct {
	ID       uuid.UUID
	Username string
	Email    string
}

type registerUserPayload struct {
	Username string `json:"username" validate:"required,alphanum,min=3,max=30"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=50"`
}
