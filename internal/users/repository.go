package users

import (
	"context"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
)

type userRepository struct {
	q *repo.Queries
}

func NewUserRepository(q *repo.Queries) *userRepository {
	return &userRepository{q: q}
}

func (r *userRepository) GetUsers(ctx context.Context, arg repo.GetUsersParams) ([]repo.GetUsersRow, error) {
	return r.q.GetUsers(ctx, arg)
}

func (r *userRepository) CreateUser(ctx context.Context, arg repo.CreateUserParams) (repo.CreateUserRow, error) {
	return r.q.CreateUser(ctx, arg)
}
