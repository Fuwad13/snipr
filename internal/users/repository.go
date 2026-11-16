package users


import (
	"context"

	repo "github.com/Fuwad13/snip/internal/db/postgresql/sqlc"
)

type userRepository interface {
    GetUsers(ctx context.Context) ([]repo.User, error)
}