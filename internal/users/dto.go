package users

import (
	"time"

	"github.com/google/uuid"
)

type UserBase struct {
	Username string `json:"username" validate:"required,alphanum,min=3,max=30"`
	FullName string `json:"full_name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
}

type CreateUserRequest struct {
	UserBase
	Password string `json:"password" validate:"required,min=8"`
}

type UserResponse struct {
	ID uuid.UUID `json:"id"`
	UserBase
	CreatedAt time.Time `json:"created_at"`
}

type UpdateUserRequest struct {
	Username *string `json:"username" validate:"omitempty,alphanum,min=3,max=30"`
	FullName *string `json:"full_name" validate:"omitempty,min=2,max=100"`
	Email    *string `json:"email" validate:"omitempty,email"`
}
