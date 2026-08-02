package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/satya-platform/satya-backend/internal/pkg/response"
	"github.com/satya-platform/satya-backend/internal/usecase"
)

type AuthHandler struct {
	authUC *usecase.AuthUseCase
}

func NewAuthHandler(authUC *usecase.AuthUseCase) *AuthHandler {
	return &AuthHandler{authUC: authUC}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var input usecase.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "ERR_INVALID_PAYLOAD", err.Error(), nil)
		return
	}

	result, err := h.authUC.Login(input)
	if err != nil {
		response.JSONError(c, http.StatusUnauthorized, "ERR_LOGIN_FAILED", err.Error(), nil)
		return
	}

	response.JSONSuccess(c, http.StatusOK, "AUTH_SUCCESS", "Login berhasil", result)
}
