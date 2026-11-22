package users

import (
	"context"

	repo "github.com/Fuwad13/snip/internal/db/postgresql/sqlc"
)

type userRepository struct {
	q *repo.Queries
}

func NewRepository(q *repo.Queries) *userRepository {
	return &userRepository{q: q}
}

func (r *userRepository) GetUsers(ctx context.Context) ([]repo.User, error) {
	return r.q.GetUsers(ctx)
}
