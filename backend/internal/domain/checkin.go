package domain

import (
	"time"

	"github.com/google/uuid"
)

type CheckinLog struct {
	LogID         uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"log_id"`
	TicketID      uuid.UUID `gorm:"type:uuid;not null" json:"ticket_id"`
	ScannedBy     uuid.UUID `gorm:"type:uuid;not null" json:"scanned_by"`
	ScannedAt     time.Time `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"scanned_at"`
	GateLocation  string    `gorm:"type:varchar(100);not null" json:"gate_location"`
	DeviceID      string    `gorm:"type:varchar(100);not null" json:"device_id"`
	IsOfflineSync bool      `gorm:"type:boolean;not null;default:false" json:"is_offline_sync"`
}

func (CheckinLog) TableName() string {
	return "checkin_logs"
}

type CheckinRepository interface {
	CreateLog(log *CheckinLog) error
	GetOccupancyCount(eventID uuid.UUID) (int64, error)
}
