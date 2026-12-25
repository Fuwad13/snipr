package links

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/Fuwad13/snipr/internal/httpx"
	"github.com/Fuwad13/snipr/internal/jsonx"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ClickRecorder interface {
	RecordClick(ctx context.Context, linkID int64, ipAddr, userAgent, referrer string, location httpx.Location) error
}

type LinkHandler struct {
	service  *LinkService
	clicks   ClickRecorder
	validate *validator.Validate
	logger   *zap.SugaredLogger
}

func NewLinkHandler(service *LinkService, clicks ClickRecorder, v *validator.Validate, logger *zap.SugaredLogger) *LinkHandler {
	return &LinkHandler{
		service:  service,
		clicks:   clicks,
		validate: v,
		logger:   logger,
	}
}

const (
	defaultLinksLimit  int32 = 20
	maxLinksLimit      int32 = 100
	defaultLinksOffset int32 = 0
)

// ShortenLink godoc
//
//	@Summary		Shorten a link
//	@Description	Create a new shortened link (optionally associated with the authenticated user)
//	@Tags			links
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		shortenLinkPayload	true	"Link shorten payload"
//	@Success		201		{object}	LinkResponse
//	@Failure		400		{object}	jsonx.ErrorResponse
//	@Failure		401		{object}	jsonx.ErrorResponse
//	@Failure		409		{object}	jsonx.ErrorResponse
//	@Failure		422		{object}	jsonx.ValidationErrorResponse
//	@Failure		500		{object}	jsonx.ErrorResponse
//	@Router			/links/shorten [post]
func (h *LinkHandler) ShortenLink(w http.ResponseWriter, r *http.Request) {
	var userID *uuid.UUID
	if user, ok := httpx.UserFromContext(r.Context()); ok {
		userID = &user.ID
	}

	var req shortenLinkPayload
	if !jsonx.ReadAndValidate(w, r, h.validate, &req) {
		return
	}

	link, err := h.service.ShortenLink(r.Context(), userID, req)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	if err := jsonx.Write(w, http.StatusCreated, toLinkResponse(link)); err != nil {
		h.logger.Errorw("Failed to write shorten link response", "error", err)
		h.handleError(w, r, err)
	}
}

// GetLinks godoc
//
//	@Summary		List links
//	@Description	Get a paginated list of links owned by the authenticated user
//	@Tags			links
//	@Produce		json
//	@Param			limit		query	int		false	"Maximum number of links to return (default 20, max 100)"
//	@Param			offset		query	int		false	"Number of links to skip (default 0)"
//	@Param			search		query	string	false	"Filter by short code or original URL"
//	@Param			is_active	query	bool	false	"Filter by active status"
//	@Security		BearerAuth
//	@Success		200	{object}	PaginatedLinksResponse
//	@Failure		400	{object}	jsonx.ErrorResponse
//	@Failure		401	{object}	jsonx.ErrorResponse
//	@Failure		500	{object}	jsonx.ErrorResponse
//	@Router			/links [get]
func (h *LinkHandler) GetLinks(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFromContext(r.Context())
	if !ok {
		_ = jsonx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	limit := defaultLinksLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		parsed, err := strconv.ParseInt(v, 10, 32)
		if err != nil || parsed <= 0 {
			_ = jsonx.WriteError(w, http.StatusBadRequest, "invalid limit query parameter")
			return
		}
		limit = min(int32(parsed), maxLinksLimit)
	}

	offset := defaultLinksOffset
	if v := r.URL.Query().Get("offset"); v != "" {
		parsed, err := strconv.ParseInt(v, 10, 32)
		if err != nil || parsed < 0 {
			_ = jsonx.WriteError(w, http.StatusBadRequest, "invalid offset query parameter")
			return
		}
		offset = int32(parsed)
	}

	var search *string
	if v := r.URL.Query().Get("search"); v != "" {
		search = &v
	}

	var isActive *bool
	if v := r.URL.Query().Get("is_active"); v != "" {
		parsed, err := strconv.ParseBool(v)
		if err != nil {
			_ = jsonx.WriteError(w, http.StatusBadRequest, "invalid is_active query parameter")
			return
		}
		isActive = &parsed
	}

	items, total, err := h.service.GetLinks(r.Context(), user.ID, limit, offset, search, isActive)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	resp := PaginatedLinksResponse{
		Items:  toLinkWithClicksResponses(items),
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}
	if err := jsonx.Write(w, http.StatusOK, resp); err != nil {
		h.logger.Errorw("Failed to write links response", "error", err)
		h.handleError(w, r, err)
	}
}

// GetLink godoc
//
//	@Summary		Get a link
//	@Description	Get a single link owned by the authenticated user
//	@Tags			links
//	@Produce		json
//	@Param			id	path	int	true	"Link ID"
//	@Security		BearerAuth
//	@Success		200	{object}	LinkResponse
//	@Failure		400	{object}	jsonx.ErrorResponse
//	@Failure		401	{object}	jsonx.ErrorResponse
//	@Failure		404	{object}	jsonx.ErrorResponse
//	@Failure		500	{object}	jsonx.ErrorResponse
//	@Router			/links/{id} [get]
func (h *LinkHandler) GetLink(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFromContext(r.Context())
	if !ok {
		_ = jsonx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, ok := parseLinkID(w, r)
	if !ok {
		return
	}

	link, err := h.service.GetLink(r.Context(), id, user.ID)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	if err := jsonx.Write(w, http.StatusOK, toLinkResponse(link)); err != nil {
		h.logger.Errorw("Failed to write link response", "error", err)
		h.handleError(w, r, err)
	}
}

// UpdateLink godoc
//
//	@Summary		Update a link
//	@Description	Update destination URL or active status of a link owned by the authenticated user
//	@Tags			links
//	@Accept			json
//	@Produce		json
//	@Param			id		path	int					true	"Link ID"
//	@Param			payload	body	updateLinkPayload	true	"Link update payload"
//	@Security		BearerAuth
//	@Success		200	{object}	LinkResponse
//	@Failure		400	{object}	jsonx.ErrorResponse
//	@Failure		401	{object}	jsonx.ErrorResponse
//	@Failure		404	{object}	jsonx.ErrorResponse
//	@Failure		422	{object}	jsonx.ValidationErrorResponse
//	@Failure		500	{object}	jsonx.ErrorResponse
//	@Router			/links/{id} [patch]
func (h *LinkHandler) UpdateLink(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFromContext(r.Context())
	if !ok {
		_ = jsonx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, ok := parseLinkID(w, r)
	if !ok {
		return
	}

	var req updateLinkPayload
	if !jsonx.ReadAndValidate(w, r, h.validate, &req) {
		return
	}

	link, err := h.service.UpdateLink(r.Context(), id, user.ID, req)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	if err := jsonx.Write(w, http.StatusOK, toLinkResponse(link)); err != nil {
		h.logger.Errorw("Failed to write update link response", "error", err)
		h.handleError(w, r, err)
	}
}

// SetLinkStatus godoc
//
//	@Summary		Set link active status
//	@Description	Enable or disable a link owned by the authenticated user
//	@Tags			links
//	@Accept			json
//	@Produce		json
//	@Param			id		path	int						true	"Link ID"
//	@Param			payload	body	setLinkStatusPayload	true	"Link status payload"
//	@Security		BearerAuth
//	@Success		200	{object}	LinkResponse
//	@Failure		400	{object}	jsonx.ErrorResponse
//	@Failure		401	{object}	jsonx.ErrorResponse
//	@Failure		404	{object}	jsonx.ErrorResponse
//	@Failure		422	{object}	jsonx.ValidationErrorResponse
//	@Failure		500	{object}	jsonx.ErrorResponse
//	@Router			/links/{id}/status [patch]
func (h *LinkHandler) SetLinkStatus(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFromContext(r.Context())
	if !ok {
		_ = jsonx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, ok := parseLinkID(w, r)
	if !ok {
		return
	}

	var req setLinkStatusPayload
	if !jsonx.ReadAndValidate(w, r, h.validate, &req) {
		return
	}

	link, err := h.service.SetLinkActiveStatus(r.Context(), id, user.ID, *req.IsActive)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	if err := jsonx.Write(w, http.StatusOK, toLinkResponse(link)); err != nil {
		h.logger.Errorw("Failed to write link status response", "error", err)
		h.handleError(w, r, err)
	}
}

// DeleteLink godoc
//
//	@Summary		Delete a link
//	@Description	Delete a link owned by the authenticated user
//	@Tags			links
//	@Param			id	path	int	true	"Link ID"
//	@Security		BearerAuth
//	@Success		204
//	@Failure		400	{object}	jsonx.ErrorResponse
//	@Failure		401	{object}	jsonx.ErrorResponse
//	@Failure		404	{object}	jsonx.ErrorResponse
//	@Failure		500	{object}	jsonx.ErrorResponse
//	@Router			/links/{id} [delete]
func (h *LinkHandler) DeleteLink(w http.ResponseWriter, r *http.Request) {
	user, ok := httpx.UserFromContext(r.Context())
	if !ok {
		_ = jsonx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, ok := parseLinkID(w, r)
	if !ok {
		return
	}

	if err := h.service.DeleteLink(r.Context(), id, user.ID); err != nil {
		h.handleError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Redirect resolves a short code and redirects the client to the original URL.
func (h *LinkHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")
	if shortCode == "" {
		_ = jsonx.WriteError(w, http.StatusNotFound, "link not found")
		return
	}

	target, err := h.service.ResolveShortCode(r.Context(), shortCode)
	if err != nil {
		h.handleError(w, r, err)
		return
	}

	if h.clicks != nil {
		ipAddr := middleware.GetClientIP(r.Context())
		userAgent := r.UserAgent()
		referrer := r.Referer()
		location := httpx.LocationFromContext(r.Context())
		go func(linkID int64, ip, ua, ref string, loc httpx.Location) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := h.clicks.RecordClick(ctx, linkID, ip, ua, ref, loc); err != nil {
				h.logger.Errorw("Failed to record click", "link_id", linkID, "error", err)
			}
		}(target.ID, ipAddr, userAgent, referrer, location)
	}

	http.Redirect(w, r, target.OriginalUrl, http.StatusFound)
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

func (h *LinkHandler) handleError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrLinkNotFound):
		_ = jsonx.WriteError(w, http.StatusNotFound, "link not found")

	case errors.Is(err, ErrShortCodeAlreadyExists):
		_ = jsonx.WriteError(w, http.StatusConflict, "short code already exists")

	case errors.Is(err, ErrInvalidURL), errors.Is(err, ErrInvalidShortCode), errors.Is(err, ErrReservedShortCode):
		_ = jsonx.WriteError(w, http.StatusUnprocessableEntity, err.Error())

	case errors.Is(err, ErrNoUpdateFields):
		_ = jsonx.WriteError(w, http.StatusBadRequest, err.Error())

	default:
		h.logger.Errorw("unhandled error in links handler",
			"error", err,
			"method", r.Method,
			"path", r.URL.Path,
			"request_id", middleware.GetReqID(r.Context()),
		)
		_ = jsonx.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
