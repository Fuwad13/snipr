package links

import (
	"context"
	"crypto/sha256"
	"errors"
	"math/big"
	"net/url"
	"regexp"
	"strings"

	repo "github.com/Fuwad13/snipr/internal/db/postgresql/sqlc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	shortCodeLength     = 7
	shortCodeMaxRetries = 5
	base62Alphabet      = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

var shortCodePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

var reservedShortCodes = map[string]struct{}{
	"v1":          {},
	"api":         {},
	"health":      {},
	"swagger":     {},
	"links":       {},
	"users":       {},
	"sign-in":     {},
	"sign-up":     {},
	"admin":       {},
	"docs":        {},
	"robots.txt":  {},
	"favicon.ico": {},
	"dashboard":   {},
	"settings":    {},
	"profile":     {},
	"logout":      {},
	"login":       {},
	"register":    {},
	"reset":       {},
	"forgot":      {},
	"verify":      {},
	"not-found":   {},
	"sign-out":    {},
	"_next":       {},
	"styleguide":  {},
}

type LinkService struct {
	repo *linkRepository
}

func NewLinkService(repo *linkRepository) *LinkService {
	return &LinkService{repo: repo}
}

func (s *LinkService) ShortenLink(ctx context.Context, userID *uuid.UUID, req shortenLinkPayload) (repo.Link, error) {
	if err := validateHTTPURL(req.OriginalURL); err != nil {
		return repo.Link{}, err
	}

	if req.ShortCode != nil {
		if !shortCodePattern.MatchString(*req.ShortCode) {
			return repo.Link{}, ErrInvalidShortCode
		}
		if isReservedShortCode(*req.ShortCode) {
			return repo.Link{}, ErrReservedShortCode
		}
		link, err := s.repo.CreateLink(ctx, repo.CreateLinkParams{
			ShortCode:   *req.ShortCode,
			OriginalUrl: req.OriginalURL,
			UserID:      userID,
		})
		if err != nil {
			if isUniqueViolation(err) {
				return repo.Link{}, ErrShortCodeAlreadyExists
			}
			return repo.Link{}, err
		}
		return link, nil
	}

	for range shortCodeMaxRetries {
		shortCode, err := generateShortCode(req.OriginalURL)
		if err != nil {
			return repo.Link{}, err
		}
		if isReservedShortCode(shortCode) {
			continue
		}

		link, err := s.repo.CreateLink(ctx, repo.CreateLinkParams{
			ShortCode:   shortCode,
			OriginalUrl: req.OriginalURL,
			UserID:      userID,
		})
		if err != nil {
			if isUniqueViolation(err) {
				continue
			}
			return repo.Link{}, err
		}
		return link, nil
	}

	return repo.Link{}, ErrShortCodeAlreadyExists
}

func (s *LinkService) GetLinks(ctx context.Context, userID uuid.UUID, limit, offset int32, search *string, isActive *bool) ([]repo.GetLinksWithClickCountsByUserIDRow, int64, error) {
	var searchParam pgtype.Text
	if search != nil && *search != "" {
		searchParam = pgtype.Text{String: *search, Valid: true}
	}

	var isActiveParam pgtype.Bool
	if isActive != nil {
		isActiveParam = pgtype.Bool{Bool: *isActive, Valid: true}
	}

	items, err := s.repo.GetLinksWithClickCountsByUserID(ctx, repo.GetLinksWithClickCountsByUserIDParams{
		UserID:    &userID,
		IsActive:  isActiveParam,
		Search:    searchParam,
		RowOffset: offset,
		RowLimit:  limit,
	})
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.CountLinksByUserID(ctx, repo.CountLinksByUserIDParams{
		UserID:   &userID,
		IsActive: isActiveParam,
		Search:   searchParam,
	})
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

func (s *LinkService) GetLink(ctx context.Context, id int64, userID uuid.UUID) (repo.Link, error) {
	link, err := s.repo.GetLinkByIDAndUserID(ctx, repo.GetLinkByIDAndUserIDParams{
		ID:     id,
		UserID: &userID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return repo.Link{}, ErrLinkNotFound
		}
		return repo.Link{}, err
	}
	return link, nil
}

func (s *LinkService) UpdateLink(ctx context.Context, id int64, userID uuid.UUID, req updateLinkPayload) (repo.Link, error) {
	if req.OriginalURL == nil && req.IsActive == nil {
		return repo.Link{}, ErrNoUpdateFields
	}

	var urlParam pgtype.Text
	if req.OriginalURL != nil {
		if err := validateHTTPURL(*req.OriginalURL); err != nil {
			return repo.Link{}, err
		}
		urlParam = pgtype.Text{String: *req.OriginalURL, Valid: true}
	}

	var isActiveParam pgtype.Bool
	if req.IsActive != nil {
		isActiveParam = pgtype.Bool{Bool: *req.IsActive, Valid: true}
	}

	link, err := s.repo.UpdateLink(ctx, repo.UpdateLinkParams{
		ID:          id,
		UserID:      &userID,
		OriginalUrl: urlParam,
		IsActive:    isActiveParam,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return repo.Link{}, ErrLinkNotFound
		}
		return repo.Link{}, err
	}
	return link, nil
}

func (s *LinkService) SetLinkActiveStatus(ctx context.Context, id int64, userID uuid.UUID, isActive bool) (repo.Link, error) {
	link, err := s.repo.SetLinkActiveStatus(ctx, repo.SetLinkActiveStatusParams{
		ID:       id,
		UserID:   &userID,
		IsActive: isActive,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return repo.Link{}, ErrLinkNotFound
		}
		return repo.Link{}, err
	}
	return link, nil
}

func (s *LinkService) DeleteLink(ctx context.Context, id int64, userID uuid.UUID) error {
	err := s.repo.DeleteLink(ctx, repo.DeleteLinkParams{
		ID:     id,
		UserID: &userID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrLinkNotFound
	}
	return err
}

func (s *LinkService) ResolveShortCode(ctx context.Context, shortCode string) (repo.GetRedirectTargetByShortCodeRow, error) {
	target, err := s.repo.GetRedirectTargetByShortCode(ctx, shortCode)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return repo.GetRedirectTargetByShortCodeRow{}, ErrLinkNotFound
		}
		return repo.GetRedirectTargetByShortCodeRow{}, err
	}
	return target, nil
}

func generateShortCode(originalURL string) (string, error) {
	nonce, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}

	digest := sha256.Sum256([]byte(nonce.String() + originalURL))
	encoded := encodeBase62(digest[:])

	for len(encoded) < shortCodeLength {
		encoded = "0" + encoded
	}
	return encoded[:shortCodeLength], nil
}

func encodeBase62(data []byte) string {
	num := new(big.Int).SetBytes(data)
	if num.Sign() == 0 {
		return "0"
	}

	base := big.NewInt(62)
	mod := new(big.Int)
	var chars []byte

	for num.Sign() > 0 {
		num.DivMod(num, base, mod)
		chars = append(chars, base62Alphabet[mod.Int64()])
	}

	for i, j := 0, len(chars)-1; i < j; i, j = i+1, j-1 {
		chars[i], chars[j] = chars[j], chars[i]
	}

	return string(chars)
}

func isReservedShortCode(code string) bool {
	_, exists := reservedShortCodes[strings.ToLower(code)]
	return exists
}

func validateHTTPURL(raw string) error {
	parsed, err := url.ParseRequestURI(raw)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return ErrInvalidURL
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}
