package users

import (
	"context"

	repo "github.com/Fuwad13/snip/internal/db/postgresql/sqlc"
)

type userService struct {
	repo *userRepository
}

func NewUserService(repo *userRepository) *userService {
	return &userService{repo: repo}
}

func (s *userService) GetUsers(ctx context.Context) ([]repo.User, error) {
	return s.repo.GetUsers(ctx)
}

func (s *userService) CreateUser(ctx context.Context, req CreateUserRequest) (repo.User, error) {
	return s.repo.CreateUser(ctx, repo.CreateUserParams{
		Username:     req.Username,
		FullName:     req.FullName,
		Email:          req.Email,
		PasswordHash: req.Password,
	})
}
