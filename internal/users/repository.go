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

func (r *userRepository) ListUsers(ctx context.Context, arg repo.ListUsersParams) ([]repo.ListUsersRow, error) {
	return r.q.ListUsers(ctx, arg)
}

func (r *userRepository) CreateUser(ctx context.Context, arg repo.CreateUserParams) (repo.CreateUserRow, error) {
	return r.q.CreateUser(ctx, arg)
}
