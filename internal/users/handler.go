package users

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/Fuwad13/snipr/internal/jsonx"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

type UserHandler struct {
	service  *userService
	validate *validator.Validate
	logger   *zap.SugaredLogger
}

func NewUserHandler(service *userService, v *validator.Validate, logger *zap.SugaredLogger) *UserHandler {
	return &UserHandler{
		service:  service,
		validate: v,
		logger:   logger,
	}
}

const (
	defaultUsersLimit  int32 = 20
	maxUsersLimit      int32 = 100
	defaultUsersOffset int32 = 0
)

// GetUsers godoc
//
//	@Summary		Get users
//	@Description	Get a paginated list of users
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			limit	query	int	false	"Maximum number of users to return (default 20, max 100)"
//	@Param			offset	query	int	false	"Number of users to skip (default 0)"
//	@Security		BearerAuth
//	@Success		200	{array}		UserResponse
//	@Failure		400	{object}	jsonx.ErrorResponse
//	@Failure		500	{object}	jsonx.ErrorResponse
//	@Router			/users [get]
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	limit := defaultUsersLimit
	if v := r.URL.Query().Get("limit"); v != "" {
		parsed, err := strconv.ParseInt(v, 10, 32)
		if err != nil || parsed <= 0 {
			_ = jsonx.WriteError(w, http.StatusBadRequest, "invalid limit query parameter")
			return
		}
		limit = min(int32(parsed), maxUsersLimit)
	}

	offset := defaultUsersOffset
	if v := r.URL.Query().Get("offset"); v != "" {
		parsed, err := strconv.ParseInt(v, 10, 32)
		if err != nil || parsed < 0 {
			_ = jsonx.WriteError(w, http.StatusBadRequest, "invalid offset query parameter")
			return
		}
		offset = int32(parsed)
	}

	users, err := h.service.GetUsers(r.Context(), limit, offset)
	if err != nil {
		h.logger.Errorw("Failed to get users", "error", err)
		h.handleError(w, r, err)
		return
	}

	if err := jsonx.Write(w, http.StatusOK, toUserResponses(users)); err != nil {
		h.logger.Errorw("Failed to write users response", "error", err)
		h.handleError(w, r, err)
		return
	}
}

// CreateUser godoc
//
//	@Summary		Create a user
//	@Description	Create a new user account
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			payload	body		createUserPayload	true	"User creation payload"
//	@Success		201		{object}	UserResponse
//	@Failure		400		{object}	jsonx.ErrorResponse
//	@Failure		409		{object}	jsonx.ErrorResponse
//	@Failure		422		{object}	jsonx.ValidationErrorResponse
//	@Failure		500		{object}	jsonx.ErrorResponse
//	@!Router		/users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req createUserPayload
	if !jsonx.ReadAndValidate(w, r, h.validate, &req) {
		return
	}

	user, err := h.service.CreateUser(r.Context(), req)
	if err != nil {
		h.logger.Errorw("Failed to create user", "error", err)
		h.handleError(w, r, err)
		return
	}

	if err := jsonx.Write(w, http.StatusCreated, toUserResponse(user)); err != nil {
		h.logger.Errorw("Failed to write user response", "error", err)
		h.handleError(w, r, err)
		return
	}
}

func (h *UserHandler) handleError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrUserNotFound):
		_ = jsonx.WriteError(w, http.StatusNotFound, "user not found")

	case errors.Is(err, ErrEmailAlreadyExists):
		_ = jsonx.WriteError(w, http.StatusConflict, "a user with this email already exists")

	default:
		h.logger.Errorw("unhandled error in users handler",
			"error", err,
			"method", r.Method,
			"path", r.URL.Path,
			"request_id", middleware.GetReqID(r.Context()),
		)
		_ = jsonx.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
