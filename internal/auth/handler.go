package auth

import (
	"net/http"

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

func (h *AuthHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var req registerUserPayload
}
