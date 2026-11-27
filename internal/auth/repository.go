package auth

import (
	"context"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
	"github.com/google/uuid"
)

type authRepository struct {
	q *repo.Queries
}

func NewAuthRepository(q *repo.Queries) *authRepository {
	return &authRepository{q: q}
}

func (r *authRepository) getUserByID(ctx context.Context, id uuid.UUID) (repo.GetUserByIDRow, error) {
	return r.q.GetUserByID(ctx, id)
}

func (r *authRepository) createUser(ctx context.Context, arg repo.CreateUserParams) (repo.CreateUserRow, error) {
	return r.q.CreateUser(ctx, arg)
}

func (r *authRepository) getUserForLoginByEmail(ctx context.Context, email string) (repo.User, error) {
	return r.q.GetUserForLoginByEmail(ctx, email)
}
