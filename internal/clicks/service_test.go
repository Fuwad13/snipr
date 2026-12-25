package clicks

import (
	"testing"
	"time"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
)

func TestExtractReferrerDomain(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"https://www.google.com/search?q=snip", "google.com"},
		{"https://GitHub.com/Fuwad13/snip", "github.com"},
		{"http://localhost:3000/dashboard", "localhost"},
	}

	for _, tc := range tests {
		if got := extractReferrerDomain(tc.raw); got != tc.want {
			t.Fatalf("extractReferrerDomain(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestNormalizeIP(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{"", ""},
		{"192.168.1.1:54321", "192.168.1.1"},
		{"[::1]:8080", "::1"},
		{"203.0.113.10", "203.0.113.10"},
	}

	for _, tc := range tests {
		if got := normalizeIP(tc.raw); got != tc.want {
			t.Fatalf("normalizeIP(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestParseUserAgent(t *testing.T) {
	tests := []struct {
		name       string
		ua         string
		wantDevice repo.DeviceType
		wantBot    bool
	}{
		{
			name:       "empty",
			ua:         "",
			wantDevice: repo.DeviceTypeUnknown,
			wantBot:    false,
		},
		{
			name:       "desktop chrome",
			ua:         "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
			wantDevice: repo.DeviceTypeDesktop,
			wantBot:    false,
		},
		{
			name:       "mobile safari",
			ua:         "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
			wantDevice: repo.DeviceTypeMobile,
			wantBot:    false,
		},
		{
			name:       "tablet ipad",
			ua:         "Mozilla/5.0 (iPad; CPU OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1",
			wantDevice: repo.DeviceTypeTablet,
			wantBot:    false,
		},
		{
			name:       "curl bot",
			ua:         "curl/8.4.0",
			wantDevice: repo.DeviceTypeBot,
			wantBot:    true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := parseUserAgent(tc.ua)
			if got.Device != tc.wantDevice {
				t.Fatalf("device = %q, want %q", got.Device, tc.wantDevice)
			}
			if got.IsBot != tc.wantBot {
				t.Fatalf("isBot = %v, want %v", got.IsBot, tc.wantBot)
			}
		})
	}
}

func TestValidateAnalyticsParams(t *testing.T) {
	now := time.Now().UTC()

	if err := validateAnalyticsParams(now.Add(-time.Hour), now, "day"); err != nil {
		t.Fatalf("expected valid params, got %v", err)
	}
	if err := validateAnalyticsParams(now, now, "day"); err != ErrInvalidTimeRange {
		t.Fatalf("expected ErrInvalidTimeRange, got %v", err)
	}
	if err := validateAnalyticsParams(now.Add(-time.Hour), now, "year"); err != ErrInvalidBucket {
		t.Fatalf("expected ErrInvalidBucket, got %v", err)
	}
}

func TestNormalizeCountryCode(t *testing.T) {
	tests := []struct {
		raw  string
		want string
	}{
		{"", ""},
		{"BD", "BD"},
		{" bd ", "BD"},
		{"XX", ""},
		{"T1", ""},
		{"BGD", ""},
	}

	for _, tc := range tests {
		if got := normalizeCountryCode(tc.raw); got != tc.want {
			t.Fatalf("normalizeCountryCode(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}

func TestTextParam(t *testing.T) {
	tests := []struct {
		name   string
		val    string
		maxLen int
		want   string
		valid  bool
	}{
		{"empty", "", 10, "", false},
		{"short", "Dhaka", 10, "Dhaka", true},
		{"no limit", "Dhaka", 0, "Dhaka", true},
		{"cuts between characters", "ঢাকা", 2, "ঢা", true},
		{"fits by characters", "São", 3, "São", true},
		{"drops invalid bytes", "a\xffb\x00", 10, "ab", true},
		{"only invalid bytes", "\xff", 10, "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := textParam(tc.val, tc.maxLen)
			if got.String != tc.want || got.Valid != tc.valid {
				t.Fatalf("got (%q, %v), want (%q, %v)", got.String, got.Valid, tc.want, tc.valid)
			}
		})
	}
}
