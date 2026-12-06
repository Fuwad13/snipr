package users

import (
	"context"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type userService struct {
	repo *userRepository
}

func NewUserService(repo *userRepository) *userService {
	return &userService{repo: repo}
}

func (s *userService) GetUsers(ctx context.Context, limit, offset int32) ([]repo.GetUsersRow, error) {
	return s.repo.GetUsers(ctx, repo.GetUsersParams{
		Limit:  limit,
		Offset: offset,
	})
}

func (s *userService) CreateUser(ctx context.Context, req createUserPayload) (repo.CreateUserRow, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return repo.CreateUserRow{}, err
	}
	return s.repo.CreateUser(ctx, repo.CreateUserParams{
		ID:           id,
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: pgtype.Text{Valid: true, String: req.Password},
	})
}
