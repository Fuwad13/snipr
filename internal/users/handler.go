package users

import (
	"errors"
	"net/http"

	"github.com/Fuwad13/snip/internal/jsonx"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

type Handler struct {
	service  *userService
	validate *validator.Validate
	logger   *zap.SugaredLogger
}

func NewHandler(service *userService, v *validator.Validate, logger *zap.SugaredLogger) *Handler {
	return &Handler{
		service:  service,
		validate: v,
		logger:   logger,
	}
}

func (h *Handler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.service.GetUsers(r.Context())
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

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if !jsonx.ReadAndValidate(w, r, h.validate, &req) {
		return
	}

	response := map[string]string{
		"id":      "dummy-user-id",
		"name":    "Dummy User",
		"email":   "dummy@example.com",
		"message": "user created",
	}

	_ = jsonx.Write(w, http.StatusCreated, response)
}

func (h *Handler) handleError(w http.ResponseWriter, r *http.Request, err error) {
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
