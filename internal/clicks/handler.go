package clicks

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Fuwad13/snipr/internal/httpx"
	"github.com/Fuwad13/snipr/internal/jsonx"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
)

const (
	defaultClicksLimit  int32 = 20
	maxClicksLimit      int32 = 100
	defaultClicksOffset int32 = 0
)

type ClickHandler struct {
	service *ClickService
	logger  *zap.SugaredLogger
}

func NewClickHandler(service *ClickService, logger *zap.SugaredLogger) *ClickHandler {
	return &ClickHandler{
		service: service,
		logger:  logger,
	}
}

// GetLinkClicks godoc
//
//	@Summary		List clicks for a link
//	@Description	Get a paginated list of raw click events for a link owned by the authenticated user
//	@Tags			clicks
//	@Produce		json
//	@Param			id		path	int	true	"Link ID"
//	@Param			limit	query	int	false	"Maximum number of clicks to return (default 20, max 100)"
//	@Param			offset	query	int	false	"Number of clicks to skip (default 0)"
//	@Security		BearerAuth
//	@Success		200	{object}	PaginatedClicksResponse
//	@Failure		400	{object}	jsonx.ErrorResponse
//	@Failure		401	{object}	jsonx.ErrorResponse
//	@Failure		404	{object}	jsonx.ErrorResponse
//	@Failure		500	{object}	jsonx.ErrorResponse
//	@Router			/links/{id}/clicks [get]
func (h *ClickHandler) GetLinkClicks(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFromContext(r.Context())
	if !ok {
		_ = jsonx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	linkID, ok := parseLinkID(w, r)
	if !ok {
		return
	}

	limit := defaultClicksLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		parsed, err := strconv.ParseInt(v, 10, 32)
		if err != nil || parsed <= 0 {
			_ = jsonx.WriteError(w, http.StatusBadRequest, "invalid limit query parameter")
			return
		}
		limit = min(int32(parsed), maxClicksLimit)
	}

	offset := defaultClicksOffset
	if v := r.URL.Query().Get("offset"); v != "" {
		parsed, err := strconv.ParseInt(v, 10, 32)
		if err != nil || parsed < 0 {
			_ = jsonx.WriteError(w, http.StatusBadRequest, "invalid offset query parameter")
			return
		}
		offset = int32(parsed)
	}

	items, total, err := h.service.GetLinkClicks(r.Context(), linkID, user.ID, limit, offset)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	resp := PaginatedClicksResponse{
		Items:  toClickResponses(items),
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}
	if err := jsonx.Write(w, http.StatusOK, resp); err != nil {
		h.logger.Errorw("Failed to write link clicks response", "error", err)
		h.handleError(w, r, err)
	}
}

// GetLinkAnalytics godoc
//
//	@Summary		Get analytics for a link
//	@Description	Get summary, time series, referrers, geo, and device/browser/OS breakdowns for a link owned by the authenticated user
//	@Tags			clicks
//	@Produce		json
//	@Param			id			path	int		true	"Link ID"
//	@Param			from		query	string	false	"Start timestamp (RFC3339, default 30 days ago)"
//	@Param			to			query	string	false	"End timestamp (RFC3339, default now)"
//	@Param			bucket		query	string	false	"Time series bucket: hour, day, week, or month (default day)"
//	@Param			row_limit	query	int		false	"Max rows per breakdown (default 10, max 100)"
//	@Security		BearerAuth
//	@Success		200	{object}	LinkAnalyticsResponse
//	@Failure		400	{object}	jsonx.ErrorResponse
//	@Failure		401	{object}	jsonx.ErrorResponse
//	@Failure		404	{object}	jsonx.ErrorResponse
//	@Failure		500	{object}	jsonx.ErrorResponse
//	@Router			/links/{id}/analytics [get]
func (h *ClickHandler) GetLinkAnalytics(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFromContext(r.Context())
	if !ok {
		_ = jsonx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	linkID, ok := parseLinkID(w, r)
	if !ok {
		return
	}

	from, to, bucket, rowLimit, ok := parseAnalyticsQuery(w, r)
	if !ok {
		return
	}

	analytics, err := h.service.GetLinkAnalytics(r.Context(), linkID, user.ID, from, to, bucket, rowLimit)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	if err := jsonx.Write(w, http.StatusOK, analytics); err != nil {
		h.logger.Errorw("Failed to write link analytics response", "error", err)
		h.handleError(w, r, err)
	}
}

// GetUserAnalytics godoc
//
//	@Summary		Get dashboard analytics for the authenticated user
//	@Description	Get click summary, time series, and top performing links across all links owned by the authenticated user
//	@Tags			clicks
//	@Produce		json
//	@Param			from		query	string	false	"Start timestamp (RFC3339, default 30 days ago)"
//	@Param			to			query	string	false	"End timestamp (RFC3339, default now)"
//	@Param			bucket		query	string	false	"Time series bucket: hour, day, week, or month (default day)"
//	@Param			row_limit	query	int		false	"Max top links to return (default 10, max 100)"
//	@Security		BearerAuth
//	@Success		200	{object}	UserAnalyticsResponse
//	@Failure		400	{object}	jsonx.ErrorResponse
//	@Failure		401	{object}	jsonx.ErrorResponse
//	@Failure		500	{object}	jsonx.ErrorResponse
//	@Router			/analytics [get]
func (h *ClickHandler) GetUserAnalytics(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFromContext(r.Context())
	if !ok {
		_ = jsonx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	from, to, bucket, rowLimit, ok := parseAnalyticsQuery(w, r)
	if !ok {
		return
	}

	analytics, err := h.service.GetUserAnalytics(r.Context(), user.ID, from, to, bucket, rowLimit)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	if err := jsonx.Write(w, http.StatusOK, analytics); err != nil {
		h.logger.Errorw("Failed to write user analytics response", "error", err)
		h.handleError(w, r, err)
	}
}

func parseLinkID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	raw := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		_ = jsonx.WriteError(w, http.StatusBadRequest, "invalid link id")
		return 0, false
	}
	return id, true
}

func parseAnalyticsQuery(w http.ResponseWriter, r *http.Request) (from, to time.Time, bucket string, rowLimit int32, ok bool) {
	q := r.URL.Query()
	now := time.Now().UTC()

	to = now
	if v := q.Get("to"); v != "" {
		parsed, err := time.Parse(time.RFC3339, v)
		if err != nil {
			_ = jsonx.WriteError(w, http.StatusBadRequest, "invalid to query parameter (expected RFC3339)")
			return time.Time{}, time.Time{}, "", 0, false
		}
		to = parsed.UTC()
	}

	from = to.Add(-DefaultAnalyticsWindow)
	if v := q.Get("from"); v != "" {
		parsed, err := time.Parse(time.RFC3339, v)
		if err != nil {
			_ = jsonx.WriteError(w, http.StatusBadRequest, "invalid from query parameter (expected RFC3339)")
			return time.Time{}, time.Time{}, "", 0, false
		}
		from = parsed.UTC()
	}

	bucket = DefaultBucket
	if v := q.Get("bucket"); v != "" {
		bucket = v
	}

	rowLimit = DefaultBreakdownLimit
	if v := q.Get("row_limit"); v != "" {
		parsed, err := strconv.ParseInt(v, 10, 32)
		if err != nil || parsed <= 0 {
			_ = jsonx.WriteError(w, http.StatusBadRequest, "invalid row_limit query parameter")
			return time.Time{}, time.Time{}, "", 0, false
		}
		rowLimit = min(int32(parsed), MaxBreakdownLimit)
	}

	return from, to, bucket, rowLimit, true
}

func (h *ClickHandler) handleError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrLinkNotFound):
		_ = jsonx.WriteError(w, http.StatusNotFound, "link not found")

	case errors.Is(err, ErrInvalidTimeRange), errors.Is(err, ErrInvalidBucket):
		_ = jsonx.WriteError(w, http.StatusBadRequest, err.Error())

	default:
		h.logger.Errorw("unhandled error in clicks handler",
			"error", err,
			"method", r.Method,
			"path", r.URL.Path,
			"request_id", middleware.GetReqID(r.Context()),
		)
		_ = jsonx.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
