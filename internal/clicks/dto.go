package clicks

import (
	"time"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
	"github.com/jackc/pgx/v5/pgtype"
)

type ClickResponse struct {
	ID             int64     `json:"id"`
	LinkID         int64     `json:"link_id"`
	ClickedAt      time.Time `json:"clicked_at"`
	IPAddr         *string   `json:"ip_addr,omitempty"`
	UserAgent      *string   `json:"user_agent,omitempty"`
	Referrer       *string   `json:"referrer,omitempty"`
	ReferrerDomain *string   `json:"referrer_domain,omitempty"`
	CountryCode    *string   `json:"country_code,omitempty"`
	Region         *string   `json:"region,omitempty"`
	City           *string   `json:"city,omitempty"`
	Device         string    `json:"device"`
	Browser        *string   `json:"browser,omitempty"`
	OS             *string   `json:"os,omitempty"`
	IsBot          bool      `json:"is_bot"`
}

type PaginatedClicksResponse struct {
	Items  []ClickResponse `json:"items"`
	Total  int64           `json:"total"`
	Limit  int32           `json:"limit"`
	Offset int32           `json:"offset"`
}

type LinkClickSummaryResponse struct {
	TotalClicks    int64      `json:"total_clicks"`
	UniqueVisitors int64      `json:"unique_visitors"`
	BotClicks      int64      `json:"bot_clicks"`
	HumanClicks    int64      `json:"human_clicks"`
	FirstClickAt   *time.Time `json:"first_click_at,omitempty"`
	LastClickAt    *time.Time `json:"last_click_at,omitempty"`
}

type TimeSeriesPointResponse struct {
	Bucket         time.Time `json:"bucket"`
	Clicks         int64     `json:"clicks"`
	UniqueVisitors int64     `json:"unique_visitors"`
}

type ReferrerStatResponse struct {
	ReferrerDomain string `json:"referrer_domain"`
	Clicks         int64  `json:"clicks"`
}

type CountryStatResponse struct {
	CountryCode string `json:"country_code"`
	Clicks      int64  `json:"clicks"`
}

type CityStatResponse struct {
	CountryCode *string `json:"country_code,omitempty"`
	City        *string `json:"city,omitempty"`
	Clicks      int64   `json:"clicks"`
}

type DeviceStatResponse struct {
	Device string `json:"device"`
	Clicks int64  `json:"clicks"`
}

type BrowserStatResponse struct {
	Browser string `json:"browser"`
	Clicks  int64  `json:"clicks"`
}

type OSStatResponse struct {
	OS     string `json:"os"`
	Clicks int64  `json:"clicks"`
}

type LinkAnalyticsResponse struct {
	LinkID     int64                     `json:"link_id"`
	From       time.Time                 `json:"from"`
	To         time.Time                 `json:"to"`
	Bucket     string                    `json:"bucket"`
	Summary    LinkClickSummaryResponse  `json:"summary"`
	TimeSeries []TimeSeriesPointResponse `json:"time_series"`
	Referrers  []ReferrerStatResponse    `json:"referrers"`
	Countries  []CountryStatResponse     `json:"countries"`
	Cities     []CityStatResponse        `json:"cities"`
	Devices    []DeviceStatResponse      `json:"devices"`
	Browsers   []BrowserStatResponse     `json:"browsers"`
	OS         []OSStatResponse          `json:"os"`
}

type UserClickSummaryResponse struct {
	TotalClicks    int64 `json:"total_clicks"`
	UniqueVisitors int64 `json:"unique_visitors"`
}

type UserTimeSeriesPointResponse struct {
	Bucket time.Time `json:"bucket"`
	Clicks int64     `json:"clicks"`
}

type UserTopLinkResponse struct {
	ID          int64  `json:"id"`
	ShortCode   string `json:"short_code"`
	OriginalURL string `json:"original_url"`
	Clicks      int64  `json:"clicks"`
}

type UserAnalyticsResponse struct {
	From       time.Time                     `json:"from"`
	To         time.Time                     `json:"to"`
	Bucket     string                        `json:"bucket"`
	Summary    UserClickSummaryResponse      `json:"summary"`
	TimeSeries []UserTimeSeriesPointResponse `json:"time_series"`
	TopLinks   []UserTopLinkResponse         `json:"top_links"`
}

func pgTextPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	v := t.String
	return &v
}

func timePtrIfNonZero(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	v := t
	return &v
}

func toClickResponse(c repo.Click) ClickResponse {
	return ClickResponse{
		ID:             c.ID,
		LinkID:         c.LinkID,
		ClickedAt:      c.ClickedAt,
		IPAddr:         pgTextPtr(c.IpAddr),
		UserAgent:      pgTextPtr(c.UserAgent),
		Referrer:       pgTextPtr(c.Referrer),
		ReferrerDomain: pgTextPtr(c.ReferrerDomain),
		CountryCode:    pgTextPtr(c.CountryCode),
		Region:         pgTextPtr(c.Region),
		City:           pgTextPtr(c.City),
		Device:         string(c.Device),
		Browser:        pgTextPtr(c.Browser),
		OS:             pgTextPtr(c.Os),
		IsBot:          c.IsBot,
	}
}

func toClickResponses(items []repo.Click) []ClickResponse {
	res := make([]ClickResponse, len(items))
	for i, c := range items {
		res[i] = toClickResponse(c)
	}
	return res
}

func toTimeSeriesResponses(rows []repo.GetClicksTimeSeriesRow) []TimeSeriesPointResponse {
	res := make([]TimeSeriesPointResponse, len(rows))
	for i, r := range rows {
		res[i] = TimeSeriesPointResponse{
			Bucket:         r.Bucket,
			Clicks:         r.Clicks,
			UniqueVisitors: r.UniqueVisitors,
		}
	}
	return res
}

func toReferrerResponses(rows []repo.GetTopReferrersRow) []ReferrerStatResponse {
	res := make([]ReferrerStatResponse, len(rows))
	for i, r := range rows {
		res[i] = ReferrerStatResponse{
			ReferrerDomain: r.ReferrerDomain,
			Clicks:         r.Clicks,
		}
	}
	return res
}

func toCountryResponses(rows []repo.GetTopCountriesRow) []CountryStatResponse {
	res := make([]CountryStatResponse, len(rows))
	for i, r := range rows {
		res[i] = CountryStatResponse{
			CountryCode: r.CountryCode,
			Clicks:      r.Clicks,
		}
	}
	return res
}

func toCityResponses(rows []repo.GetTopCitiesRow) []CityStatResponse {
	res := make([]CityStatResponse, len(rows))
	for i, r := range rows {
		res[i] = CityStatResponse{
			CountryCode: pgTextPtr(r.CountryCode),
			City:        pgTextPtr(r.City),
			Clicks:      r.Clicks,
		}
	}
	return res
}

func toDeviceResponses(rows []repo.GetDeviceBreakdownRow) []DeviceStatResponse {
	res := make([]DeviceStatResponse, len(rows))
	for i, r := range rows {
		res[i] = DeviceStatResponse{
			Device: string(r.Device),
			Clicks: r.Clicks,
		}
	}
	return res
}

func toBrowserResponses(rows []repo.GetBrowserBreakdownRow) []BrowserStatResponse {
	res := make([]BrowserStatResponse, len(rows))
	for i, r := range rows {
		res[i] = BrowserStatResponse{
			Browser: r.Browser,
			Clicks:  r.Clicks,
		}
	}
	return res
}

func toOSResponses(rows []repo.GetOSBreakdownRow) []OSStatResponse {
	res := make([]OSStatResponse, len(rows))
	for i, r := range rows {
		res[i] = OSStatResponse{
			OS:     r.Os,
			Clicks: r.Clicks,
		}
	}
	return res
}

func toUserTimeSeriesResponses(rows []repo.GetUserClicksTimeSeriesRow) []UserTimeSeriesPointResponse {
	res := make([]UserTimeSeriesPointResponse, len(rows))
	for i, r := range rows {
		res[i] = UserTimeSeriesPointResponse{
			Bucket: r.Bucket,
			Clicks: r.Clicks,
		}
	}
	return res
}

func toUserTopLinkResponses(rows []repo.GetUserTopLinksRow) []UserTopLinkResponse {
	res := make([]UserTopLinkResponse, len(rows))
	for i, r := range rows {
		res[i] = UserTopLinkResponse{
			ID:          r.ID,
			ShortCode:   r.ShortCode,
			OriginalURL: r.OriginalUrl,
			Clicks:      r.Clicks,
		}
	}
	return res
}
