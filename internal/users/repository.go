package users

import (
	"context"

	repo "github.com/Fuwad13/snip/internal/db/postgresql/sqlc"
)

type userRepository struct {
	q *repo.Queries
}

func NewUserRepository(q *repo.Queries) *userRepository {
	return &userRepository{q: q}
}

func (r *userRepository) GetUsers(ctx context.Context) ([]repo.User, error) {
	return r.q.GetUsers(ctx)
}

func (r *userRepository) CreateUser(ctx context.Context, arg repo.CreateUserParams) (repo.User, error) {
	return r.q.CreateUser(ctx, arg)
}
