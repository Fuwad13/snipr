package clicks

import (
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
)

func mustLoad(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestAnalyticsQueryValidate(t *testing.T) {
	now := time.Now().UTC()
	valid := AnalyticsQuery{From: now.Add(-time.Hour), To: now, Bucket: "day"}

	tests := []struct {
		name   string
		change func(*AnalyticsQuery)
		want   error
	}{
		{"valid", func(*AnalyticsQuery) {}, nil},
		{"valid split", func(q *AnalyticsQuery) { q.Split = "source" }, nil},
		{"empty range", func(q *AnalyticsQuery) { q.From = now }, ErrInvalidTimeRange},
		{"unknown bucket", func(q *AnalyticsQuery) { q.Bucket = "year" }, ErrInvalidBucket},
		{"unknown split", func(q *AnalyticsQuery) { q.Split = "city" }, ErrInvalidSplit},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q := valid
			tc.change(&q)
			if err := q.validate(); err != tc.want {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestParseAnalyticsQuery(t *testing.T) {
	tests := []struct {
		query    string
		wantOK   bool
		wantZone string
	}{
		{"", true, "UTC"},
		{"tz=Asia/Dhaka&compare=previous&split=kind", true, "Asia/Dhaka"},
		{"tz=Mars/Olympus", false, ""},
		{"tz=Local", false, ""},
		{"compare=year", false, ""},
	}
	for _, tc := range tests {
		t.Run(tc.query, func(t *testing.T) {
			w := httptest.NewRecorder()
			q, ok := parseAnalyticsQuery(w, httptest.NewRequest("GET", "/?"+tc.query, nil))
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v (%s)", ok, tc.wantOK, w.Body)
			}
			if ok && q.Location.String() != tc.wantZone {
				t.Fatalf("zone = %s, want %s", q.Location, tc.wantZone)
			}
		})
	}
}

func TestBucketStarts(t *testing.T) {
	tests := []struct {
		name, zone, bucket, from, to string
		want                         []string
	}{
		{
			"day in UTC", "UTC", "day", "2026-12-23T20:00:00Z", "2026-12-25T01:00:00Z",
			[]string{"2026-12-23T00:00:00Z", "2026-12-24T00:00:00Z", "2026-12-25T00:00:00Z"},
		},
		{
			"day in Dhaka", "Asia/Dhaka", "day", "2026-12-23T20:00:00Z", "2026-12-25T01:00:00Z",
			[]string{"2026-12-24T00:00:00+06:00", "2026-12-25T00:00:00+06:00"},
		},
		{
			"end is exclusive", "Asia/Dhaka", "day", "2026-12-23T18:00:00Z", "2026-12-24T18:00:00Z",
			[]string{"2026-12-24T00:00:00+06:00"},
		},
		{
			"hour with a half-hour offset", "Asia/Kolkata", "hour", "2026-12-24T18:45:00Z", "2026-12-24T19:45:00Z",
			[]string{"2026-12-25T00:00:00+05:30", "2026-12-25T01:00:00+05:30"},
		},
		{
			"weeks start on Monday", "Asia/Dhaka", "week", "2026-12-20T10:00:00Z", "2026-12-25T01:00:00Z",
			[]string{"2026-12-14T00:00:00+06:00", "2026-12-21T00:00:00+06:00"},
		},
		{
			"months", "Asia/Dhaka", "month", "2026-11-15T00:00:00Z", "2027-01-02T00:00:00Z",
			[]string{"2026-11-01T00:00:00+06:00", "2026-12-01T00:00:00+06:00", "2027-01-01T00:00:00+06:00"},
		},
		{
			"day across a clock change", "Europe/Berlin", "day", "2026-10-24T10:00:00Z", "2026-10-26T10:00:00Z",
			[]string{"2026-10-24T00:00:00+02:00", "2026-10-25T00:00:00+02:00", "2026-10-26T00:00:00+01:00"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			from, _ := time.Parse(time.RFC3339, tc.from)
			to, _ := time.Parse(time.RFC3339, tc.to)
			starts, ok := bucketStarts(from, to, tc.bucket, mustLoad(t, tc.zone))
			if !ok {
				t.Fatal("too many buckets")
			}
			got := mapSlice(starts, func(s time.Time) string { return s.Format(time.RFC3339) })
			if !slices.Equal(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}

	t.Run("too many", func(t *testing.T) {
		to := time.Now()
		if _, ok := bucketStarts(to.AddDate(-1, 0, 0), to, "hour", time.UTC); ok {
			t.Fatal("expected a year of hours to be refused")
		}
	})
}

func TestFillTimeSeries(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	got := fillTimeSeries(
		[]time.Time{day(1), day(2), day(3)},
		[]repo.GetClicksTimeSeriesRow{{Bucket: day(1), Clicks: 4, UniqueVisitors: 3}, {Bucket: day(3).Add(time.Hour), Clicks: 2, UniqueVisitors: 1}},
	)
	want := []TimeSeriesPointResponse{{day(1), 4, 3}, {day(2), 0, 0}, {day(3), 2, 1}}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestSplitSeries(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	got := splitSeries([]time.Time{day(1), day(2)}, []repo.GetClicksTimeSeriesSplitRow{
		{Bucket: day(1), Key: "", IsOther: true, Clicks: 9},
		{Bucket: day(1), Key: "github.com", Clicks: 1},
		{Bucket: day(2), Key: "github.com", Clicks: 1},
		{Bucket: day(2), Key: "direct", Clicks: 5},
	})
	want := []SplitSeriesResponse{
		{Key: "direct", Total: 5, Clicks: []int64{0, 5}},
		{Key: "github.com", Total: 2, Clicks: []int64{1, 1}},
		{IsOther: true, Total: 9, Clicks: []int64{9, 0}},
	}
	if !slices.EqualFunc(got, want, func(a, b SplitSeriesResponse) bool {
		return a.Key == b.Key && a.IsOther == b.IsOther && a.Total == b.Total && slices.Equal(a.Clicks, b.Clicks)
	}) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
