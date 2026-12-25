package clicks

import (
	"context"
	"errors"
	"net"
	"net/url"
	"strings"
	"unicode/utf8"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
	"github.com/Fuwad13/snipr/internal/httpx"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type ClickService struct {
	repo *clickRepository
}

func NewClickService(repo *clickRepository) *ClickService {
	return &ClickService{repo: repo}
}

func (s *ClickService) RecordClick(ctx context.Context, linkID int64, ipAddr, userAgent, referrer string, location httpx.Location) error {
	cleanIP := normalizeIP(ipAddr)
	refDomain := extractReferrerDomain(referrer)
	ua := parseUserAgent(userAgent)

	_, err := s.repo.CreateClick(ctx, repo.CreateClickParams{
		LinkID:         linkID,
		IpAddr:         textParam(cleanIP, 64),
		UserAgent:      textParam(strings.TrimSpace(userAgent), 0),
		Referrer:       textParam(strings.TrimSpace(referrer), 0),
		ReferrerDomain: textParam(refDomain, 255),
		CountryCode:    textParam(normalizeCountryCode(location.CountryCode), 2),
		Region:         textParam(strings.TrimSpace(location.Region), 100),
		City:           textParam(strings.TrimSpace(location.City), 100),
		Device:         ua.Device,
		Browser:        textParam(ua.Browser, 50),
		Os:             textParam(ua.OS, 50),
		IsBot:          ua.IsBot,
	})
	return err
}

func (s *ClickService) GetLinkClicks(ctx context.Context, linkID int64, userID uuid.UUID, limit, offset int32) ([]repo.Click, int64, error) {
	if err := s.ensureLinkOwnership(ctx, linkID, userID); err != nil {
		return nil, 0, err
	}

	items, err := s.repo.GetClicksByLinkID(ctx, repo.GetClicksByLinkIDParams{
		LinkID: linkID,
		UserID: &userID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.CountClicksByLinkID(ctx, linkID)
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (s *ClickService) ensureLinkOwnership(ctx context.Context, linkID int64, userID uuid.UUID) error {
	_, err := s.repo.GetLinkByIDAndUserID(ctx, repo.GetLinkByIDAndUserIDParams{
		ID:     linkID,
		UserID: &userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrLinkNotFound
		}
		return err
	}
	return nil
}

func textParam(val string, maxLen int) pgtype.Text {
	val = strings.ReplaceAll(strings.ToValidUTF8(val, ""), "\x00", "")
	if val == "" {
		return pgtype.Text{}
	}
	if maxLen > 0 && utf8.RuneCountInString(val) > maxLen {
		val = string([]rune(val)[:maxLen])
	}
	return pgtype.Text{String: val, Valid: true}
}

func normalizeIP(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if host, _, err := net.SplitHostPort(raw); err == nil {
		return host
	}
	return raw
}

func normalizeCountryCode(raw string) string {
	code := strings.ToUpper(strings.TrimSpace(raw))
	if len(code) != 2 || code == "XX" {
		return ""
	}
	for _, c := range code {
		if c < 'A' || c > 'Z' {
			return ""
		}
	}
	return code
}

func extractReferrerDomain(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	host := strings.ToLower(parsed.Hostname())
	return strings.TrimPrefix(host, "www.")
}

type uaInfo struct {
	Device  repo.DeviceType
	Browser string
	OS      string
	IsBot   bool
}

var botTokens = []string{
	"bot", "crawl", "spider", "slurp", "mediapartners", "curl", "wget",
	"python-requests", "go-http-client", "httpie", "postman", "insomnia",
	"headless", "lighthouse", "pagespeed", "facebookexternalhit", "twitterbot",
	"slackbot", "discordbot", "telegrambot", "whatsapp", "bingpreview",
}

func parseUserAgent(raw string) uaInfo {
	if strings.TrimSpace(raw) == "" {
		return uaInfo{Device: repo.DeviceTypeUnknown}
	}
	lower := strings.ToLower(raw)

	for _, tok := range botTokens {
		if strings.Contains(lower, tok) {
			return uaInfo{
				Device:  repo.DeviceTypeBot,
				Browser: "Bot",
				OS:      detectOS(lower),
				IsBot:   true,
			}
		}
	}

	return uaInfo{
		Device:  detectDevice(lower),
		Browser: detectBrowser(lower),
		OS:      detectOS(lower),
		IsBot:   false,
	}
}

func detectDevice(lower string) repo.DeviceType {
	switch {
	case strings.Contains(lower, "ipad") || strings.Contains(lower, "tablet") ||
		(strings.Contains(lower, "android") && !strings.Contains(lower, "mobile")):
		return repo.DeviceTypeTablet
	case strings.Contains(lower, "mobile") || strings.Contains(lower, "iphone") ||
		strings.Contains(lower, "ipod") || strings.Contains(lower, "android"):
		return repo.DeviceTypeMobile
	case strings.Contains(lower, "windows") || strings.Contains(lower, "macintosh") ||
		strings.Contains(lower, "linux") || strings.Contains(lower, "x11") ||
		strings.Contains(lower, "cros"):
		return repo.DeviceTypeDesktop
	default:
		return repo.DeviceTypeUnknown
	}
}

func detectBrowser(lower string) string {
	switch {
	case strings.Contains(lower, "edg/") || strings.Contains(lower, "edge/"):
		return "Edge"
	case strings.Contains(lower, "opr/") || strings.Contains(lower, "opera"):
		return "Opera"
	case strings.Contains(lower, "firefox/") || strings.Contains(lower, "fxios"):
		return "Firefox"
	case strings.Contains(lower, "samsungbrowser"):
		return "Samsung Internet"
	case strings.Contains(lower, "chrome/") || strings.Contains(lower, "crios"):
		return "Chrome"
	case strings.Contains(lower, "safari/") && !strings.Contains(lower, "chrome"):
		return "Safari"
	default:
		return "Other"
	}
}

func detectOS(lower string) string {
	switch {
	case strings.Contains(lower, "iphone") || strings.Contains(lower, "ipad") || strings.Contains(lower, "ipod"):
		return "iOS"
	case strings.Contains(lower, "android"):
		return "Android"
	case strings.Contains(lower, "windows"):
		return "Windows"
	case strings.Contains(lower, "mac os x") || strings.Contains(lower, "macintosh"):
		return "macOS"
	case strings.Contains(lower, "cros"):
		return "ChromeOS"
	case strings.Contains(lower, "linux"):
		return "Linux"
	default:
		return "Other"
	}
}
