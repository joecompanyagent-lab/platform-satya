package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/satya-platform/satya-backend/internal/pkg/response"
	"github.com/satya-platform/satya-backend/internal/usecase"
)

type VillageAdminHandler struct {
	adminUseCase *usecase.VillageAdminUseCase
}

func NewVillageAdminHandler(adminUseCase *usecase.VillageAdminUseCase) *VillageAdminHandler {
	return &VillageAdminHandler{
		adminUseCase: adminUseCase,
	}
}

type RecordAssetPayload struct {
	TenantID        string    `json:"tenant_id" binding:"required"`
	AssetCode       string    `json:"asset_code" binding:"required"`
	PermendagriCode string    `json:"permendagri_code" binding:"required"`
	AssetName       string    `json:"asset_name" binding:"required"`
	Category        string    `json:"category"`
	Location        string    `json:"location"`
	AcquisitionCost float64   `json:"acquisition_cost"`
	AcquisitionDate time.Time `json:"acquisition_date"`
}

func (h *VillageAdminHandler) RecordAsset(c *gin.Context) {
	var p RecordAssetPayload
	if err := c.ShouldBindJSON(&p); err != nil {
		response.JSONError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "Payload tidak valid: "+err.Error(), nil)
		return
	}

	tenantID, err := uuid.Parse(p.TenantID)
	if err != nil {
		response.JSONError(c, http.StatusBadRequest, "INVALID_TENANT_ID", "Tenant ID tidak valid", nil)
		return
	}

	result, err := h.adminUseCase.RecordAsset(tenantID, p.AssetCode, p.PermendagriCode, p.AssetName, p.Category, p.Location, p.AcquisitionCost, p.AcquisitionDate)
	if err != nil {
		response.JSONError(c, http.StatusBadRequest, "ASSET_RECORD_FAILED", err.Error(), nil)
		return
	}

	response.JSONSuccess(c, http.StatusCreated, "SUCCESS", "Aset desa berhasil terdaftar", result)
}

type RecordStuntingPayload struct {
	TenantID        string    `json:"tenant_id" binding:"required"`
	ChildNIK        string    `json:"child_nik" binding:"required"`
	ChildName       string    `json:"child_name" binding:"required"`
	Gender          string    `json:"gender" binding:"required"`
	MotherName      string    `json:"mother_name"`
	PosyanduName    string    `json:"posyandu_name"`
	DateOfBirth     time.Time `json:"date_of_birth" binding:"required"`
	MeasurementDate time.Time `json:"measurement_date" binding:"required"`
	HeightCm        float64   `json:"height_cm" binding:"required"`
	WeightKg        float64   `json:"weight_kg" binding:"required"`
}

func (h *VillageAdminHandler) RecordStunting(c *gin.Context) {
	var p RecordStuntingPayload
	if err := c.ShouldBindJSON(&p); err != nil {
		response.JSONError(c, http.StatusBadRequest, "INVALID_PAYLOAD", "Payload tidak valid: "+err.Error(), nil)
		return
	}

	tenantID, err := uuid.Parse(p.TenantID)
	if err != nil {
		response.JSONError(c, http.StatusBadRequest, "INVALID_TENANT_ID", "Tenant ID tidak valid", nil)
		return
	}

	result, err := h.adminUseCase.CalculateStuntingRisk(tenantID, p.ChildNIK, p.ChildName, p.Gender, p.MotherName, p.PosyanduName, p.DateOfBirth, p.MeasurementDate, p.HeightCm, p.WeightKg)
	if err != nil {
		response.JSONError(c, http.StatusBadRequest, "STUNTING_CALCULATION_FAILED", err.Error(), nil)
		return
	}

	response.JSONSuccess(c, http.StatusCreated, "SUCCESS", "Data posyandu dan analisis stunting berhasil dicatat", result)
}
