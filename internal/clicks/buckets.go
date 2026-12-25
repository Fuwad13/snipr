package clicks

import (
	"cmp"
	"slices"
	"sort"
	"time"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
)

const maxBuckets = 2000

func bucketStarts(from, to time.Time, bucket string, loc *time.Location) ([]time.Time, bool) {
	var starts []time.Time
	for t := truncateToBucket(from.In(loc), bucket); t.Before(to); t = nextBucket(t, bucket) {
		if len(starts) == maxBuckets {
			return nil, false
		}
		starts = append(starts, t)
	}
	return starts, true
}

func truncateToBucket(t time.Time, bucket string) time.Time {
	y, m, d := t.Date()
	switch bucket {
	case "hour":
		return t.Add(-time.Duration(t.Minute())*time.Minute - time.Duration(t.Second())*time.Second - time.Duration(t.Nanosecond()))
	case "week":
		return time.Date(y, m, d-(int(t.Weekday())+6)%7, 0, 0, 0, 0, t.Location())
	case "month":
		return time.Date(y, m, 1, 0, 0, 0, 0, t.Location())
	default:
		return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
	}
}

func nextBucket(t time.Time, bucket string) time.Time {
	y, m, d := t.Date()
	switch bucket {
	case "hour":
		return t.Add(time.Hour)
	case "week":
		return time.Date(y, m, d+7, 0, 0, 0, 0, t.Location())
	case "month":
		return time.Date(y, m+1, 1, 0, 0, 0, 0, t.Location())
	default:
		return time.Date(y, m, d+1, 0, 0, 0, 0, t.Location())
	}
}

// Postgres and Go can disagree by an hour where a clock change skips midnight, so this
// takes the nearest start.
func bucketIndex(starts []time.Time, t time.Time) int {
	i := sort.Search(len(starts), func(i int) bool { return !starts[i].Before(t) })
	if i == len(starts) || (i > 0 && t.Sub(starts[i-1]) < starts[i].Sub(t)) {
		i--
	}
	return i
}

func fillTimeSeries(starts []time.Time, rows []repo.GetClicksTimeSeriesRow) []TimeSeriesPointResponse {
	res := make([]TimeSeriesPointResponse, len(starts))
	for i, t := range starts {
		res[i].Bucket = t
	}
	for _, r := range rows {
		if i := bucketIndex(starts, r.Bucket); i >= 0 {
			res[i].Clicks += r.Clicks
			res[i].UniqueVisitors += r.UniqueVisitors
		}
	}
	return res
}

func splitSeries(starts []time.Time, rows []repo.GetClicksTimeSeriesSplitRow) []SplitSeriesResponse {
	type seriesKey struct {
		key   string
		other bool
	}
	index := map[seriesKey]int{}
	series := []SplitSeriesResponse{}
	for _, r := range rows {
		k := seriesKey{r.Key, r.IsOther}
		n, ok := index[k]
		if !ok {
			n = len(series)
			index[k] = n
			series = append(series, SplitSeriesResponse{Key: r.Key, IsOther: r.IsOther, Clicks: make([]int64, len(starts))})
		}
		series[n].Total += r.Clicks
		if i := bucketIndex(starts, r.Bucket); i >= 0 {
			series[n].Clicks[i] += r.Clicks
		}
	}
	slices.SortFunc(series, func(a, b SplitSeriesResponse) int {
		if a.IsOther != b.IsOther {
			if a.IsOther {
				return 1
			}
			return -1
		}
		return cmp.Or(cmp.Compare(b.Total, a.Total), cmp.Compare(a.Key, b.Key))
	})
	return series
}
