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

func (s *userService) GetUsers(ctx context.Context, limit, offset int32) ([]repo.ListUsersRow, error) {
	return s.repo.ListUsers(ctx, repo.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
}

func (s *userService) CreateUser(ctx context.Context, req createUserPayload) (repo.CreateUserRow, error) {
	return s.repo.CreateUser(ctx, repo.CreateUserParams{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: req.Password,
	})
}
