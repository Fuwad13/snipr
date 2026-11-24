package auth

import (
	"net/http"
	"strings"

	"github.com/Fuwad13/snip/internal/jsonx"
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
	var req registerUserPayload
	if !jsonx.ReadAndValidate(w, r, h.validate, &req) {
		return
	}

	user, token, err := h.svc.SignUpUser(r.Context(), req)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			_ = jsonx.WriteError(w, http.StatusConflict, "a user with this email or username already exists")
			return
		}
		h.logger.Errorw("Failed to register user", "error", err)
		_ = jsonx.WriteError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	type response struct {
		ID       string `json:"id"`
		Username string `json:"username"`
		Email    string `json:"email"`
		Token    string `json:"token"`
	}

	_ = jsonx.Write(w, http.StatusCreated, response{
		ID:       user.ID.String(),
		Username: user.Username,
		Email:    user.Email,
		Token:    token,
	})
}
