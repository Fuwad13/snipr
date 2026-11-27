package links

import (
	"context"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
)

type linkRepository struct {
	q *repo.Queries
}

func NewLinkRepository(q *repo.Queries) *linkRepository {
	return &linkRepository{q: q}
}

func (r *linkRepository) CreateLink(ctx context.Context, arg repo.CreateLinkParams) (repo.Link, error) {
	return r.q.CreateLink(ctx, arg)
}

func (r *linkRepository) UpdateLink(ctx context.Context, arg repo.UpdateLinkParams) (repo.Link, error) {
	return r.q.UpdateLink(ctx, arg)
}

func (r *linkRepository) SetLinkActiveStatus(ctx context.Context, arg repo.SetLinkActiveStatusParams) (repo.Link, error) {
	return r.q.SetLinkActiveStatus(ctx, arg)
}

func (r *linkRepository) DeleteLink(ctx context.Context, arg repo.DeleteLinkParams) (int64, error) {
	return r.q.DeleteLink(ctx, arg)
}

func (r *linkRepository) GetRedirectTargetByShortCode(ctx context.Context, shortCode string) (repo.GetRedirectTargetByShortCodeRow, error) {
	return r.q.GetRedirectTargetByShortCode(ctx, shortCode)
}

func (r *linkRepository) GetLinkByIDAndUserID(ctx context.Context, arg repo.GetLinkByIDAndUserIDParams) (repo.Link, error) {
	return r.q.GetLinkByIDAndUserID(ctx, arg)
}

func (r *linkRepository) GetLinksByUserID(ctx context.Context, arg repo.GetLinksByUserIDParams) ([]repo.Link, error) {
	return r.q.GetLinksByUserID(ctx, arg)
}

func (r *linkRepository) CountLinksByUserID(ctx context.Context, arg repo.CountLinksByUserIDParams) (int64, error) {
	return r.q.CountLinksByUserID(ctx, arg)
}

func (r *linkRepository) GetLinksWithClickCountsByUserID(ctx context.Context, arg repo.GetLinksWithClickCountsByUserIDParams) ([]repo.GetLinksWithClickCountsByUserIDRow, error) {
	return r.q.GetLinksWithClickCountsByUserID(ctx, arg)
}

func (r *linkRepository) CheckShortCodeExists(ctx context.Context, shortCode string) (bool, error) {
	return r.q.CheckShortCodeExists(ctx, shortCode)
}
