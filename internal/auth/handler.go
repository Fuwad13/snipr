package auth

import (
	"errors"
	"net/http"

	"github.com/Fuwad13/snip/internal/jsonx"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

type AuthHandler struct {
	svc      *AuthService
	validate *validator.Validate
	logger   *zap.SugaredLogger
}

func NewAuthHandler(svc *AuthService, v *validator.Validate, logger *zap.SugaredLogger) *AuthHandler {
	return &AuthHandler{
		svc:      svc,
		validate: v,
		logger:   logger,
	}
}

func (h *AuthHandler) SignUpUser(w http.ResponseWriter, r *http.Request) {
	var req signUpUserPayload
	if !jsonx.ReadAndValidate(w, r, h.validate, &req) {
		return
	}

	user, token, err := h.svc.SignUpUser(r.Context(), req)
	if err != nil {
		h.logger.Errorw("Failed to register user", "error", err)
		h.handleError(w, r, err)
		return
	}

	if err := jsonx.Write(w, http.StatusCreated, toSignUpUserResponse(user, token)); err != nil {
		h.logger.Errorw("Failed to write sign-up response", "error", err)
		h.handleError(w, r, err)
		return
	}
}

func (h *AuthHandler) SignInUser(w http.ResponseWriter, r *http.Request) {
	var req signInUserPayload
	if !jsonx.ReadAndValidate(w, r, h.validate, &req) {
		return
	}

	user, token, err := h.svc.SignInUser(r.Context(), req)
	if err != nil {
		h.logger.Errorw("Failed to sign in user", "error", err)
		h.handleError(w, r, err)
		return
	}

	if err := jsonx.Write(w, http.StatusOK, toSignInUserResponse(user, token)); err != nil {
		h.logger.Errorw("Failed to write sign-in response", "error", err)
		h.handleError(w, r, err)
		return
	}
}

func (h *AuthHandler) handleError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrDuplicateUser):
		_ = jsonx.WriteError(w, http.StatusConflict, "a user with this email or username already exists")

	case errors.Is(err, ErrInvalidCredentials):
		_ = jsonx.WriteError(w, http.StatusUnauthorized, "invalid email or password")

	default:
		h.logger.Errorw("unhandled error in auth handler",
			"error", err,
			"method", r.Method,
			"path", r.URL.Path,
			"request_id", middleware.GetReqID(r.Context()),
		)
		_ = jsonx.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
