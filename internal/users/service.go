package users

import (
	"context"

	repo "github.com/Fuwad13/snip/internal/db/postgresql/sqlc"
)

type userService struct {
	repo *userRepository
}

func NewService(repo *userRepository) *userService {
	return &userService{repo: repo}
}

func (s *userService) GetUsers(ctx context.Context) ([]repo.User, error) {
	return s.repo.GetUsers(ctx)
}
