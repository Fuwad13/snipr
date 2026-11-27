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

func (r *clickRepository) GetLinkClickSummary(ctx context.Context, arg repo.GetLinkClickSummaryParams) (repo.GetLinkClickSummaryRow, error) {
	return r.q.GetLinkClickSummary(ctx, arg)
}

func (r *clickRepository) GetClicksTimeSeries(ctx context.Context, arg repo.GetClicksTimeSeriesParams) ([]repo.GetClicksTimeSeriesRow, error) {
	return r.q.GetClicksTimeSeries(ctx, arg)
}

func (r *clickRepository) GetTopReferrers(ctx context.Context, arg repo.GetTopReferrersParams) ([]repo.GetTopReferrersRow, error) {
	return r.q.GetTopReferrers(ctx, arg)
}

func (r *clickRepository) GetTopCountries(ctx context.Context, arg repo.GetTopCountriesParams) ([]repo.GetTopCountriesRow, error) {
	return r.q.GetTopCountries(ctx, arg)
}

func (r *clickRepository) GetTopCities(ctx context.Context, arg repo.GetTopCitiesParams) ([]repo.GetTopCitiesRow, error) {
	return r.q.GetTopCities(ctx, arg)
}

func (r *clickRepository) GetDeviceBreakdown(ctx context.Context, arg repo.GetDeviceBreakdownParams) ([]repo.GetDeviceBreakdownRow, error) {
	return r.q.GetDeviceBreakdown(ctx, arg)
}

func (r *clickRepository) GetBrowserBreakdown(ctx context.Context, arg repo.GetBrowserBreakdownParams) ([]repo.GetBrowserBreakdownRow, error) {
	return r.q.GetBrowserBreakdown(ctx, arg)
}

func (r *clickRepository) GetOSBreakdown(ctx context.Context, arg repo.GetOSBreakdownParams) ([]repo.GetOSBreakdownRow, error) {
	return r.q.GetOSBreakdown(ctx, arg)
}

func (r *clickRepository) GetBotClickCount(ctx context.Context, arg repo.GetBotClickCountParams) (repo.GetBotClickCountRow, error) {
	return r.q.GetBotClickCount(ctx, arg)
}

func (r *clickRepository) GetUserClickSummary(ctx context.Context, arg repo.GetUserClickSummaryParams) (repo.GetUserClickSummaryRow, error) {
	return r.q.GetUserClickSummary(ctx, arg)
}

func (r *clickRepository) GetUserClicksTimeSeries(ctx context.Context, arg repo.GetUserClicksTimeSeriesParams) ([]repo.GetUserClicksTimeSeriesRow, error) {
	return r.q.GetUserClicksTimeSeries(ctx, arg)
}

func (r *clickRepository) GetUserTopLinks(ctx context.Context, arg repo.GetUserTopLinksParams) ([]repo.GetUserTopLinksRow, error) {
	return r.q.GetUserTopLinks(ctx, arg)
}
