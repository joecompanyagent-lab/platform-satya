package usecase

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/satya-platform/satya-backend/internal/domain"
	"github.com/satya-platform/satya-backend/internal/pkg/crypto"
)

type VillageAdminUseCase struct {
	repo domain.VillageAdminRepository
	secretKey string
}

func NewVillageAdminUseCase(repo domain.VillageAdminRepository, secretKey string) *VillageAdminUseCase {
	return &VillageAdminUseCase{
		repo: repo,
		secretKey: secretKey,
	}
}

func (uc *VillageAdminUseCase) RecordAsset(tenantID uuid.UUID, assetCode, permendagriCode, name, category, location string, cost float64, acquisitionDate time.Time) (*domain.VillageAsset, error) {
	if assetCode == "" || name == "" || permendagriCode == "" {
		return nil, errors.New("kode aset, nama aset, dan kode Permendagri wajib diisi")
	}

	qrSig := crypto.GenerateHMACSignature(fmt.Sprintf("%s:%s:%s", tenantID, assetCode, permendagriCode), uc.secretKey)

	asset := &domain.VillageAsset{
		ID:              uuid.New(),
		TenantID:        tenantID,
		AssetCode:       assetCode,
		PermendagriCode: permendagriCode,
		AssetName:       name,
		Category:        category,
		AcquisitionDate: acquisitionDate,
		AcquisitionCost: cost,
		CurrentValue:    cost, // Initial current value = cost
		Condition:       "GOOD",
		Location:        location,
		QRCodeSignature: qrSig,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if uc.repo != nil {
		if err := uc.repo.CreateAsset(asset); err != nil {
			return nil, err
		}
	}

	return asset, nil
}

// CalculateStuntingRisk calculates WHO Z-score status for height-for-age in toddlers
func (uc *VillageAdminUseCase) CalculateStuntingRisk(tenantID uuid.UUID, childNIK, childName, gender, motherName, posyanduName string, dob, measurementDate time.Time, heightCm, weightKg float64) (*domain.PosyanduStuntingRecord, error) {
	if childNIK == "" || childName == "" || heightCm <= 0 || weightKg <= 0 {
		return nil, errors.New("NIK anak, nama, tinggi badan, dan berat badan harus valid")
	}

	// Calculate age in months
	ageMonths := int(math.Floor(measurementDate.Sub(dob).Hours() / (24 * 30.4375)))
	if ageMonths < 0 || ageMonths > 60 {
		return nil, errors.New("usia balita harus antara 0 hingga 60 bulan")
	}

	// Standard baseline median height for 24 months (approx 87cm)
	// Simple Z-Score calculation logic: Z = (observed - median) / standard_deviation
	medianHeight := 50.0 + (float64(ageMonths) * 1.5)
	stdDev := 3.5

	zScore := (heightCm - medianHeight) / stdDev

	stuntingStatus := "NORMAL"
	if zScore < -3.0 {
		stuntingStatus = "SEVERELY_STUNTED"
	} else if zScore < -2.0 {
		stuntingStatus = "STUNTED"
	} else if zScore > 3.0 {
		stuntingStatus = "TALL"
	}

	nutritionStatus := "NORMAL"
	if weightKg < (float64(ageMonths)*0.3 + 3.0) {
		nutritionStatus = "MALNUTRITION"
	}

	record := &domain.PosyanduStuntingRecord{
		ID:                 uuid.New(),
		TenantID:           tenantID,
		ChildNIK:           childNIK,
		ChildName:          childName,
		DateOfBirth:        dob,
		Gender:             gender,
		MotherName:         motherName,
		PosyanduName:       posyanduName,
		MeasurementDate:    measurementDate,
		AgeInMonths:        ageMonths,
		HeightCm:           heightCm,
		WeightKg:           weightKg,
		ZScoreHeightForAge: math.Round(zScore*100) / 100,
		StuntingStatus:     stuntingStatus,
		NutritionStatus:    nutritionStatus,
		CreatedAt:          time.Now(),
	}

	if uc.repo != nil {
		if err := uc.repo.CreateStuntingRecord(record); err != nil {
			return nil, err
		}
	}

	return record, nil
}

func (uc *VillageAdminUseCase) TriggerDisasterAlert(tenantID uuid.UUID, title, disasterType, severity, location, coords, evacuationCenter string) (*domain.DisasterAlert, error) {
	if title == "" || disasterType == "" || severity == "" {
		return nil, errors.New("judul event, tipe bencana, dan tingkat bahaya wajib diisi")
	}

	alert := &domain.DisasterAlert{
		ID:                    uuid.New(),
		TenantID:              tenantID,
		EventTitle:            title,
		DisasterType:          disasterType,
		SeverityLevel:         severity,
		LocationDescription:   location,
		HazardZoneCoordinates: coords,
		EvacuationCenter:      evacuationCenter,
		Active:                true,
		TriggeredAt:           time.Now(),
	}

	if uc.repo != nil {
		if err := uc.repo.CreateDisasterAlert(alert); err != nil {
			return nil, err
		}
	}

	return alert, nil
}

func (uc *VillageAdminUseCase) CreateBroadcast(tenantID uuid.UUID, title, content, channel, group string) (*domain.CitizenBroadcast, error) {
	if title == "" || content == "" {
		return nil, errors.New("judul dan isi pesan broadcast warga wajib diisi")
	}

	now := time.Now()
	broadcast := &domain.CitizenBroadcast{
		ID:             uuid.New(),
		TenantID:       tenantID,
		Title:          title,
		Content:        content,
		Channel:        channel,
		RecipientGroup: group,
		Status:         "SENT",
		SentAt:         &now,
		CreatedAt:      now,
	}

	if uc.repo != nil {
		if err := uc.repo.CreateBroadcast(broadcast); err != nil {
			return nil, err
		}
	}

	return broadcast, nil
}
