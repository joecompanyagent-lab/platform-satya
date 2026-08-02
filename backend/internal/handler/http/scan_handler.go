package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/satya-platform/satya-backend/internal/handler/middleware"
	"github.com/satya-platform/satya-backend/internal/pkg/response"
	"github.com/satya-platform/satya-backend/internal/usecase"
)

type ScanHandler struct {
	scanUC *usecase.ScanUseCase
}

func NewScanHandler(scanUC *usecase.ScanUseCase) *ScanHandler {
	return &ScanHandler{scanUC: scanUC}
}

func (h *ScanHandler) VerifyScan(c *gin.Context) {
	userID, ok := middleware.GetAuthUserID(c)
	if !ok {
		response.JSONError(c, http.StatusUnauthorized, "ERR_UNAUTHORIZED", "User ID tidak ditemukan dalam token", nil)
		return
	}

	var input usecase.VerifyScanInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "ERR_INVALID_PAYLOAD", err.Error(), nil)
		return
	}

	input.ScannedBy = userID

	result, err := h.scanUC.VerifyAndCheckinTicket(input)
	if err != nil {
		response.JSONError(c, http.StatusConflict, "ERR_SCAN_VERIFICATION_FAILED", err.Error(), nil)
		return
	}

	response.JSONSuccess(c, http.StatusOK, "SCAN_SUCCESS", "Pemindaian tiket berhasil! Akses Diberikan.", result)
}
