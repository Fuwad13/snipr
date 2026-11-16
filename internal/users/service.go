package users

import (
	"context"

	repo "github.com/Fuwad13/snip/internal/db/postgresql/sqlc"
)

type Service interface {
	GetUsers(ctx context.Context) ([]repo.User, error)
}

type svc struct {
	repo userRepository
}

func NewService(repo userRepository) Service {
	return &svc{repo: repo}
}

func (s *svc) GetUsers(ctx context.Context) ([]repo.User, error) {
	return s.repo.GetUsers(ctx)
}
