package clicks

import (
	"context"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
)

type clickRepository struct {
	q *repo.Queries
}

func NewClickRepository(q *repo.Queries) *clickRepository {
	return &clickRepository{q: q}
}

func (r *clickRepository) CreateClick(ctx context.Context, arg repo.CreateClickParams) (repo.Click, error) {
	return r.q.CreateClick(ctx, arg)
}

func (r *clickRepository) GetLinkByIDAndUserID(ctx context.Context, arg repo.GetLinkByIDAndUserIDParams) (repo.Link, error) {
	return r.q.GetLinkByIDAndUserID(ctx, arg)
}

func (r *clickRepository) GetClicksByLinkID(ctx context.Context, arg repo.GetClicksByLinkIDParams) ([]repo.Click, error) {
	return r.q.GetClicksByLinkID(ctx, arg)
}

func (r *clickRepository) CountClicksByLinkID(ctx context.Context, linkID int64) (int64, error) {
	return r.q.CountClicksByLinkID(ctx, linkID)
}

func (r *clickRepository) GetClickSummary(ctx context.Context, arg repo.GetClickSummaryParams) (repo.GetClickSummaryRow, error) {
	return r.q.GetClickSummary(ctx, arg)
}

func (r *clickRepository) GetClicksTimeSeries(ctx context.Context, arg repo.GetClicksTimeSeriesParams) ([]repo.GetClicksTimeSeriesRow, error) {
	return r.q.GetClicksTimeSeries(ctx, arg)
}

func (r *clickRepository) GetClicksTimeSeriesSplit(ctx context.Context, arg repo.GetClicksTimeSeriesSplitParams) ([]repo.GetClicksTimeSeriesSplitRow, error) {
	return r.q.GetClicksTimeSeriesSplit(ctx, arg)
}

func (r *clickRepository) GetClicksByHour(ctx context.Context, arg repo.GetClicksByHourParams) ([]repo.GetClicksByHourRow, error) {
	return r.q.GetClicksByHour(ctx, arg)
}

func (r *clickRepository) GetClickBreakdown(ctx context.Context, arg repo.GetClickBreakdownParams) ([]repo.GetClickBreakdownRow, error) {
	return r.q.GetClickBreakdown(ctx, arg)
}

func (r *clickRepository) GetTopCities(ctx context.Context, arg repo.GetTopCitiesParams) ([]repo.GetTopCitiesRow, error) {
	return r.q.GetTopCities(ctx, arg)
}

func (r *clickRepository) GetUserTopLinks(ctx context.Context, arg repo.GetUserTopLinksParams) ([]repo.GetUserTopLinksRow, error) {
	return r.q.GetUserTopLinks(ctx, arg)
}
