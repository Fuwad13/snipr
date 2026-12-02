package links

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/Fuwad13/snipr/internal/db/cache"
	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
)

type linkRepository struct {
	q           *repo.Queries
	cacheClient cache.CacheClient
}

func NewLinkRepository(q *repo.Queries, cacheClient cache.CacheClient) *linkRepository {
	return &linkRepository{q: q, cacheClient: cacheClient}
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
	cacheKey := fmt.Sprintf("links:%v", shortCode)
	data, err := r.cacheClient.Get(ctx, cacheKey)
	if err == nil {
		var rdr repo.GetRedirectTargetByShortCodeRow
		if err := json.Unmarshal(data, &rdr); err != nil {
			return repo.GetRedirectTargetByShortCodeRow{}, err
		}
	}
	rdr, err := r.q.GetRedirectTargetByShortCode(ctx, shortCode)
	if err != nil {
		return repo.GetRedirectTargetByShortCodeRow{}, err

	}
	data, err = json.Marshal(rdr)
	if err != nil {
		return repo.GetRedirectTargetByShortCodeRow{}, err
	}
	_ = r.cacheClient.Set(ctx, cacheKey, data, 5*time.Hour)
	return rdr, nil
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
