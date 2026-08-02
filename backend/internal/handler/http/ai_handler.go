package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/satya-platform/satya-backend/internal/domain"
	"github.com/satya-platform/satya-backend/internal/pkg/response"
	"github.com/satya-platform/satya-backend/internal/usecase"
)

type AIHandler struct {
	aiUseCase *usecase.AIUseCase
}

func NewAIHandler(aiUseCase *usecase.AIUseCase) *AIHandler {
	return &AIHandler{
		aiUseCase: aiUseCase,
	}
}

func (h *AIHandler) GenerateArticle(c *gin.Context) {
	var input domain.ArticleGenerationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "Format payload tidak valid: "+err.Error(), nil)
		return
	}

	result, err := h.aiUseCase.GenerateArticle5W1H(input)
	if err != nil {
		response.JSONError(c, http.StatusBadRequest, "AI_GENERATION_FAILED", err.Error(), nil)
		return
	}

	response.JSONSuccess(c, http.StatusOK, "SUCCESS", "Artikel 5W+1H berhasil dibuat oleh Satya Writer AI", result)
}

func (h *AIHandler) OptimizeImage(c *gin.Context) {
	var input domain.ImageOptimizationInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "Format payload tidak valid: "+err.Error(), nil)
		return
	}

	result, err := h.aiUseCase.OptimizeMediaMetadata(input)
	if err != nil {
		response.JSONError(c, http.StatusBadRequest, "MEDIA_OPTIMIZATION_FAILED", err.Error(), nil)
		return
	}

	response.JSONSuccess(c, http.StatusOK, "SUCCESS", "Metadata optimasi media berhasil dihasilkan oleh Satya Media AI", result)
}

func (h *AIHandler) GenerateSEO(c *gin.Context) {
	var input domain.SEOInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "Format payload tidak valid: "+err.Error(), nil)
		return
	}

	result, err := h.aiUseCase.GenerateSEOMetadata(input)
	if err != nil {
		response.JSONError(c, http.StatusBadRequest, "SEO_GENERATION_FAILED", err.Error(), nil)
		return
	}

	response.JSONSuccess(c, http.StatusOK, "SUCCESS", "Metadata SEO berhasil dihasilkan oleh Satya SEO AI", result)
}
