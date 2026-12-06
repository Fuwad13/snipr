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

// Mutations invalidate the cached redirect target so disabled, edited, or
// deleted links stop resolving to stale destinations.

func (r *linkRepository) UpdateLink(ctx context.Context, arg repo.UpdateLinkParams) (repo.Link, error) {
	link, err := r.q.UpdateLink(ctx, arg)
	if err != nil {
		return link, err
	}
	r.invalidateRedirectTarget(ctx, link.ShortCode)
	return link, nil
}

func (r *linkRepository) SetLinkActiveStatus(ctx context.Context, arg repo.SetLinkActiveStatusParams) (repo.Link, error) {
	link, err := r.q.SetLinkActiveStatus(ctx, arg)
	if err != nil {
		return link, err
	}
	r.invalidateRedirectTarget(ctx, link.ShortCode)
	return link, nil
}

// DeleteLink returns pgx.ErrNoRows when the link does not exist or is not owned by the user.
func (r *linkRepository) DeleteLink(ctx context.Context, arg repo.DeleteLinkParams) error {
	shortCode, err := r.q.DeleteLink(ctx, arg)
	if err != nil {
		return err
	}
	r.invalidateRedirectTarget(ctx, shortCode)
	return nil
}

func (r *linkRepository) GetRedirectTargetByShortCode(ctx context.Context, shortCode string) (repo.GetRedirectTargetByShortCodeRow, error) {
	cacheKey := redirectCacheKey(shortCode)

	// Any cache failure (miss, unavailable, corrupt entry) falls back to the database.
	if data, err := r.cacheClient.Get(ctx, cacheKey); err == nil {
		var cached repo.GetRedirectTargetByShortCodeRow
		if err := json.Unmarshal(data, &cached); err == nil {
			return cached, nil
		}
	}

	rdr, err := r.q.GetRedirectTargetByShortCode(ctx, shortCode)
	if err != nil {
		return repo.GetRedirectTargetByShortCodeRow{}, err
	}

	if data, err := json.Marshal(rdr); err == nil {
		_ = r.cacheClient.Set(ctx, cacheKey, data, redirectCacheTTL)
	}
	return rdr, nil
}

const redirectCacheTTL = 5 * time.Hour

func redirectCacheKey(shortCode string) string {
	return fmt.Sprintf("links:%s", shortCode)
}

func (r *linkRepository) invalidateRedirectTarget(ctx context.Context, shortCode string) {
	_ = r.cacheClient.Delete(ctx, redirectCacheKey(shortCode))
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
