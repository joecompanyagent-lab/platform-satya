package usecase

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestVillageAdminUseCase_RecordAsset_Success(t *testing.T) {
	uc := NewVillageAdminUseCase(nil, "secret-test-key")
	tenantID := uuid.New()

	asset, err := uc.RecordAsset(tenantID, "AST-001", "1.3.1.01", "Ambulans Desa", "Kendaraan", "Kantor Desa", 250000000.0, time.Now())
	if err != nil {
		t.Fatalf("diharapkan sukses membuat aset desa, tapi dapat error: %v", err)
	}

	if asset.AssetCode != "AST-001" {
		t.Errorf("diharapkan asset_code AST-001, tapi dapat %s", asset.AssetCode)
	}

	if asset.QRCodeSignature == "" {
		t.Errorf("diharapkan QR code signature tidak kosong")
	}
}

func TestVillageAdminUseCase_CalculateStuntingRisk_Stunted(t *testing.T) {
	uc := NewVillageAdminUseCase(nil, "secret-test-key")
	tenantID := uuid.New()

	dob := time.Now().AddDate(-2, 0, 0) // 24 months old
	measDate := time.Now()

	// 24 months old toddler with height 75 cm (median is ~86cm, so Z-score < -2.5 -> STUNTED)
	record, err := uc.CalculateStuntingRisk(tenantID, "3201012345670001", "Budi Kencana", "MALE", "Siti", "Posyandu Melati", dob, measDate, 75.0, 9.5)
	if err != nil {
		t.Fatalf("diharapkan sukses menghitung risiko stunting, tapi dapat error: %v", err)
	}

	if record.StuntingStatus != "STUNTED" && record.StuntingStatus != "SEVERELY_STUNTED" {
		t.Errorf("diharapkan status STUNTED atau SEVERELY_STUNTED, tapi dapat: %s", record.StuntingStatus)
	}
}

func TestVillageAdminUseCase_TriggerDisasterAlert_Success(t *testing.T) {
	uc := NewVillageAdminUseCase(nil, "secret-test-key")
	tenantID := uuid.New()

	alert, err := uc.TriggerDisasterAlert(tenantID, "Banjir Bandang Sungai Citarum", "FLOOD", "CRITICAL", "Dusun 2 RT 04", "-6.917,107.619", "Balai Desa")
	if err != nil {
		t.Fatalf("diharapkan sukses trigger alert bencana, tapi dapat error: %v", err)
	}

	if alert.SeverityLevel != "CRITICAL" || !alert.Active {
		t.Errorf("diharapkan alert CRITICAL dan Active, tapi dapat status: %v, active: %v", alert.SeverityLevel, alert.Active)
	}
}

func TestVillageAdminUseCase_CreateBroadcast_Success(t *testing.T) {
	uc := NewVillageAdminUseCase(nil, "secret-test-key")
	tenantID := uuid.New()

	broadcast, err := uc.CreateBroadcast(tenantID, "Kerja Bakti Desa Minggu Ini", "Dihimbau seluruh warga membawa peralatan kebersihan.", "WHATSAPP", "ALL_CITIZENS")
	if err != nil {
		t.Fatalf("diharapkan sukses membuat broadcast warga, tapi dapat error: %v", err)
	}

	if broadcast.Status != "SENT" {
		t.Errorf("diharapkan status SENT, tapi dapat: %s", broadcast.Status)
	}
}
