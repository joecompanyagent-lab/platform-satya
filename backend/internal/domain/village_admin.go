package domain

import (
	"time"

	"github.com/google/uuid"
)

type VillageAsset struct {
	ID               uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	TenantID         uuid.UUID `json:"tenant_id"`
	AssetCode        string    `json:"asset_code"`
	PermendagriCode  string    `json:"permendagri_code"`
	AssetName        string    `json:"asset_name"`
	Category         string    `json:"category"`
	AcquisitionDate  time.Time `json:"acquisition_date"`
	AcquisitionCost  float64   `json:"acquisition_cost"`
	CurrentValue     float64   `json:"current_value"`
	Condition        string    `json:"condition"` // GOOD, SLIGHTLY_DAMAGED, SEVERELY_DAMAGED
	Location         string    `json:"location"`
	QRCodeSignature  string    `json:"qr_code_signature"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type PosyanduStuntingRecord struct {
	ID                  uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	TenantID            uuid.UUID `json:"tenant_id"`
	ChildNIK            string    `json:"child_nik"`
	ChildName           string    `json:"child_name"`
	DateOfBirth         time.Time `json:"date_of_birth"`
	Gender              string    `json:"gender"` // MALE, FEMALE
	MotherName          string    `json:"mother_name"`
	PosyanduName        string    `json:"posyandu_name"`
	MeasurementDate     time.Time `json:"measurement_date"`
	AgeInMonths         int       `json:"age_in_months"`
	HeightCm            float64   `json:"height_cm"`
	WeightKg            float64   `json:"weight_kg"`
	ZScoreHeightForAge  float64   `json:"z_score_height_for_age"`
	StuntingStatus      string    `json:"stunting_status"` // SEVERELY_STUNTED, STUNTED, NORMAL, TALL
	NutritionStatus     string    `json:"nutrition_status"` // SEVERE_MALNUTRITION, MALNUTRITION, NORMAL, OVERWEIGHT
	Notes               string    `json:"notes,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
}

type DisasterAlert struct {
	ID                     uuid.UUID  `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	TenantID               uuid.UUID  `json:"tenant_id"`
	EventTitle             string     `json:"event_title"`
	DisasterType           string     `json:"disaster_type"` // FLOOD, EARTHQUAKE, LANDSLIDE, FIRE
	SeverityLevel          string     `json:"severity_level"` // ADVISORY, WARNING, CRITICAL, EMERGENCY
	LocationDescription    string     `json:"location_description"`
	HazardZoneCoordinates  string     `json:"hazard_zone_coordinates,omitempty"`
	EvacuationCenter       string     `json:"evacuation_center,omitempty"`
	Active                 bool       `json:"active"`
	TriggeredAt            time.Time  `json:"triggered_at"`
	ResolvedAt             *time.Time `json:"resolved_at,omitempty"`
}

type CitizenBroadcast struct {
	ID             uuid.UUID  `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	TenantID       uuid.UUID  `json:"tenant_id"`
	Title          string     `json:"title"`
	Content        string     `json:"content"`
	Channel        string     `json:"channel"` // WHATSAPP, SMS, NOTICE_BOARD, ALL
	RecipientGroup string     `json:"recipient_group"` // ALL_CITIZENS, RT_01, KEPALA_KELUARGA
	Status         string     `json:"status"` // DRAFT, SENDING, SENT, FAILED
	SentAt         *time.Time `json:"sent_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type VillageAdminRepository interface {
	CreateAsset(asset *VillageAsset) error
	GetAssetByID(id uuid.UUID) (*VillageAsset, error)
	CreateStuntingRecord(record *PosyanduStuntingRecord) error
	GetStuntingRecordsByChildNIK(nik string) ([]PosyanduStuntingRecord, error)
	CreateDisasterAlert(alert *DisasterAlert) error
	GetActiveDisasterAlerts(tenantID uuid.UUID) ([]DisasterAlert, error)
	CreateBroadcast(broadcast *CitizenBroadcast) error
}
