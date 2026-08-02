package domain

import (
	"time"

	"github.com/google/uuid"
)

type Attendee struct {
	AttendeeID  uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"attendee_id"`
	FullName    string    `gorm:"type:varchar(150);not null" json:"full_name"`
	Email       string    `gorm:"type:varchar(255);unique;not null" json:"email"`
	PhoneNumber string    `gorm:"type:varchar(30);not null" json:"phone_number"`
	CreatedAt   time.Time `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (Attendee) TableName() string {
	return "attendees"
}

type Ticket struct {
	TicketID    uuid.UUID  `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"ticket_id"`
	EventID     uuid.UUID  `gorm:"type:uuid;not null" json:"event_id"`
	TierID      uuid.UUID  `gorm:"type:uuid;not null" json:"tier_id"`
	AttendeeID  uuid.UUID  `gorm:"type:uuid;not null" json:"attendee_id"`
	TicketCode  string     `gorm:"type:varchar(64);unique;not null" json:"ticket_code"`
	Status      string     `gorm:"type:varchar(30);not null;default:'ISSUED'" json:"status"`
	CheckedInAt *time.Time `gorm:"type:timestamptz" json:"checked_in_at,omitempty"`
	CreatedAt   time.Time  `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`

	// Relational mappings
	Event    *Event      `gorm:"foreignKey:EventID" json:"event,omitempty"`
	Tier     *TicketTier `gorm:"foreignKey:TierID" json:"tier,omitempty"`
	Attendee *Attendee   `gorm:"foreignKey:AttendeeID" json:"attendee,omitempty"`
}

func (Ticket) TableName() string {
	return "tickets"
}

type TicketRepository interface {
	CreateAttendee(attendee *Attendee) error
	FindAttendeeByEmail(email string) (*Attendee, error)
	CreateTicket(ticket *Ticket) error
	FindByTicketCode(code string) (*Ticket, error)
	UpdateTicketStatus(ticketID uuid.UUID, status string, checkedInAt time.Time) error
}
