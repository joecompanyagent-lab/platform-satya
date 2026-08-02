package domain

import (
	"time"

	"github.com/google/uuid"
)

type Event struct {
	EventID       uuid.UUID    `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"event_id"`
	Title         string       `gorm:"type:varchar(255);not null" json:"title"`
	Description   string       `gorm:"type:text" json:"description"`
	VenueName     string       `gorm:"type:varchar(255);not null" json:"venue_name"`
	VenueCapacity int          `gorm:"type:int;not null;default:0" json:"venue_capacity"`
	StartTime     time.Time    `gorm:"type:timestamptz;not null" json:"start_time"`
	EndTime       time.Time    `gorm:"type:timestamptz;not null" json:"end_time"`
	Status        string       `gorm:"type:varchar(50);not null;default:'DRAFT'" json:"status"`
	CreatedAt     time.Time    `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt     time.Time    `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
	Tiers         []TicketTier `gorm:"foreignKey:EventID;constraint:OnDelete:CASCADE" json:"tiers,omitempty"`
}

func (Event) TableName() string {
	return "events"
}

type TicketTier struct {
	TierID         uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"tier_id"`
	EventID        uuid.UUID `gorm:"type:uuid;not null" json:"event_id"`
	TierName       string    `gorm:"type:varchar(100);not null" json:"tier_name"`
	Price          float64   `gorm:"type:numeric(12,2);not null;default:0.00" json:"price"`
	TotalQuota     int       `gorm:"type:int;not null;default:0" json:"total_quota"`
	AvailableQuota int       `gorm:"type:int;not null;default:0" json:"available_quota"`
	CreatedAt      time.Time `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (TicketTier) TableName() string {
	return "ticket_tiers"
}

type EventRepository interface {
	CreateEvent(event *Event) error
	FindEventByID(id uuid.UUID) (*Event, error)
	ListEvents() ([]Event, error)
	CreateTicketTier(tier *TicketTier) error
	FindTierByID(id uuid.UUID) (*TicketTier, error)
}
