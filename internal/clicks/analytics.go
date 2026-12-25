package clicks

import (
	"context"
	"errors"
	"slices"
	"time"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/sync/errgroup"
)

const (
	DefaultAnalyticsWindow       = 30 * 24 * time.Hour
	DefaultBucket                = "day"
	DefaultTimeZone              = "UTC"
	DefaultBreakdownLimit  int32 = 10
	MaxBreakdownLimit      int32 = 100

	splitSeriesLimit     int32 = 4
	deviceBreakdownLimit int32 = 10
	parallelQueries            = 4

	pgInvalidParameterValue = "22023"
)

var validBuckets = []string{"hour", "day", "week", "month"}

var validSplits = []string{"source", "country", "device", "browser", "os", "link", "kind"}

type AnalyticsQuery struct {
	From     time.Time
	To       time.Time
	Bucket   string
	Location *time.Location
	RowLimit int32
	Compare  bool
	Split    string
}

func (q AnalyticsQuery) validate() error {
	if !q.From.Before(q.To) {
		return ErrInvalidTimeRange
	}
	if !slices.Contains(validBuckets, q.Bucket) {
		return ErrInvalidBucket
	}
	if q.Split != "" && !slices.Contains(validSplits, q.Split) {
		return ErrInvalidSplit
	}
	return nil
}

func (s *ClickService) GetLinkAnalytics(ctx context.Context, linkID int64, userID uuid.UUID, q AnalyticsQuery) (LinkAnalyticsResponse, error) {
	if err := q.validate(); err != nil {
		return LinkAnalyticsResponse{}, err
	}
	if err := s.ensureLinkOwnership(ctx, linkID, userID); err != nil {
		return LinkAnalyticsResponse{}, err
	}

	analytics, err := s.getAnalytics(ctx, userID, pgtype.Int8{Int64: linkID, Valid: true}, q)
	if err != nil {
		return LinkAnalyticsResponse{}, err
	}
	return LinkAnalyticsResponse{LinkID: linkID, AnalyticsResponse: analytics}, nil
}

func (s *ClickService) GetUserAnalytics(ctx context.Context, userID uuid.UUID, q AnalyticsQuery) (UserAnalyticsResponse, error) {
	if err := q.validate(); err != nil {
		return UserAnalyticsResponse{}, err
	}

	analytics, err := s.getAnalytics(ctx, userID, pgtype.Int8{}, q)
	if err != nil {
		return UserAnalyticsResponse{}, err
	}

	topLinks, err := s.repo.GetUserTopLinks(ctx, repo.GetUserTopLinksParams{
		UserID:   &userID,
		FromTs:   q.From,
		ToTs:     q.To,
		RowLimit: q.RowLimit,
	})
	if err != nil {
		return UserAnalyticsResponse{}, err
	}
	return UserAnalyticsResponse{AnalyticsResponse: analytics, TopLinks: toUserTopLinkResponses(topLinks)}, nil
}

func (s *ClickService) getAnalytics(ctx context.Context, userID uuid.UUID, linkID pgtype.Int8, q AnalyticsQuery) (AnalyticsResponse, error) {
	starts, filled := bucketStarts(q.From, q.To, q.Bucket, q.Location)
	if !filled && (q.Compare || q.Split != "") {
		return AnalyticsResponse{}, ErrTooManyBuckets
	}

	timeZone := q.Location.String()
	res := AnalyticsResponse{From: q.From, To: q.To, Bucket: q.Bucket, TimeZone: timeZone}

	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(parallelQueries)

	g.Go(func() error {
		summary, err := s.repo.GetClickSummary(ctx, repo.GetClickSummaryParams{
			UserID: &userID, LinkID: linkID, FromTs: q.From, ToTs: q.To,
		})
		res.Summary = toSummaryResponse(summary)
		return err
	})
	g.Go(func() error {
		rows, err := s.repo.GetClicksTimeSeries(ctx, repo.GetClicksTimeSeriesParams{
			UserID: &userID, LinkID: linkID, FromTs: q.From, ToTs: q.To, Bucket: q.Bucket, TimeZone: timeZone,
		})
		if filled {
			res.TimeSeries = fillTimeSeries(starts, rows)
		} else {
			res.TimeSeries = toTimeSeriesResponses(rows)
		}
		return err
	})
	g.Go(func() error {
		rows, err := s.repo.GetClicksByHour(ctx, repo.GetClicksByHourParams{
			UserID: &userID, LinkID: linkID, FromTs: q.From, ToTs: q.To, TimeZone: timeZone,
		})
		res.ByHour = toHourResponses(rows)
		return err
	})
	g.Go(func() error {
		rows, err := s.repo.GetTopCities(ctx, repo.GetTopCitiesParams{
			UserID: &userID, LinkID: linkID, FromTs: q.From, ToTs: q.To, RowLimit: q.RowLimit,
		})
		res.Cities = toCityResponses(rows)
		return err
	})

	breakdown := func(dimension string, limit int32, set func([]repo.GetClickBreakdownRow)) {
		g.Go(func() error {
			rows, err := s.repo.GetClickBreakdown(ctx, repo.GetClickBreakdownParams{
				Dimension: dimension, UserID: &userID, LinkID: linkID, FromTs: q.From, ToTs: q.To, RowLimit: limit,
			})
			set(rows)
			return err
		})
	}
	breakdown("source", q.RowLimit, func(rows []repo.GetClickBreakdownRow) {
		res.Referrers = mapSlice(rows, func(r repo.GetClickBreakdownRow) ReferrerStatResponse {
			return ReferrerStatResponse{ReferrerDomain: r.Key, Clicks: r.Clicks}
		})
	})
	breakdown("country", q.RowLimit, func(rows []repo.GetClickBreakdownRow) {
		res.Countries = mapSlice(rows, func(r repo.GetClickBreakdownRow) CountryStatResponse {
			return CountryStatResponse{CountryCode: r.Key, Clicks: r.Clicks}
		})
	})
	breakdown("device", deviceBreakdownLimit, func(rows []repo.GetClickBreakdownRow) {
		res.Devices = mapSlice(rows, func(r repo.GetClickBreakdownRow) DeviceStatResponse {
			return DeviceStatResponse{Device: r.Key, Clicks: r.Clicks}
		})
	})
	breakdown("browser", q.RowLimit, func(rows []repo.GetClickBreakdownRow) {
		res.Browsers = mapSlice(rows, func(r repo.GetClickBreakdownRow) BrowserStatResponse {
			return BrowserStatResponse{Browser: r.Key, Clicks: r.Clicks}
		})
	})
	breakdown("os", q.RowLimit, func(rows []repo.GetClickBreakdownRow) {
		res.OS = mapSlice(rows, func(r repo.GetClickBreakdownRow) OSStatResponse {
			return OSStatResponse{OS: r.Key, Clicks: r.Clicks}
		})
	})

	if q.Split != "" {
		g.Go(func() error {
			rows, err := s.repo.GetClicksTimeSeriesSplit(ctx, repo.GetClicksTimeSeriesSplitParams{
				UserID: &userID, LinkID: linkID, FromTs: q.From, ToTs: q.To,
				Bucket: q.Bucket, TimeZone: timeZone, Dimension: q.Split, SeriesLimit: splitSeriesLimit,
			})
			res.Split = &SplitResponse{By: q.Split, Series: splitSeries(starts, rows)}
			return err
		})
	}

	if q.Compare {
		window := q.To.Sub(q.From)
		previous := &PreviousPeriodResponse{From: q.From.Add(-window), To: q.From}
		res.Previous = previous
		g.Go(func() error {
			summary, err := s.repo.GetClickSummary(ctx, repo.GetClickSummaryParams{
				UserID: &userID, LinkID: linkID, FromTs: previous.From, ToTs: previous.To,
			})
			previous.Summary = toSummaryResponse(summary)
			return err
		})
		g.Go(func() error {
			rows, err := s.repo.GetClicksTimeSeries(ctx, repo.GetClicksTimeSeriesParams{
				UserID: &userID, LinkID: linkID, FromTs: previous.From, ToTs: previous.To,
				Bucket: q.Bucket, TimeZone: timeZone, ShiftSeconds: window.Seconds(),
			})
			previous.TimeSeries = fillTimeSeries(starts, rows)
			return err
		})
	}

	if err := g.Wait(); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgInvalidParameterValue {
			return AnalyticsResponse{}, ErrInvalidTimeZone
		}
		return AnalyticsResponse{}, err
	}
	return res, nil
}
