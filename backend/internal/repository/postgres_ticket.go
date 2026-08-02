package repository

import (
	"time"

	"github.com/google/uuid"
	"github.com/satya-platform/satya-backend/internal/domain"
	"gorm.io/gorm"
)

type ticketRepo struct {
	db *gorm.DB
}

func NewTicketRepository(db *gorm.DB) domain.TicketRepository {
	return &ticketRepo{db: db}
}

func (r *ticketRepo) CreateAttendee(attendee *domain.Attendee) error {
	return r.db.Create(attendee).Error
}

func (r *ticketRepo) FindAttendeeByEmail(email string) (*domain.Attendee, error) {
	var attendee domain.Attendee
	if err := r.db.Where("email = ?", email).First(&attendee).Error; err != nil {
		return nil, err
	}
	return &attendee, nil
}

func (r *ticketRepo) CreateTicket(ticket *domain.Ticket) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// Create ticket
		if err := tx.Create(ticket).Error; err != nil {
			return err
		}
		// Decrement available quota
		if err := tx.Model(&domain.TicketTier{}).
			Where("tier_id = ? AND available_quota > 0", ticket.TierID).
			UpdateColumn("available_quota", gorm.Expr("available_quota - ?", 1)).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *ticketRepo) FindByTicketCode(code string) (*domain.Ticket, error) {
	var ticket domain.Ticket
	if err := r.db.Preload("Event").Preload("Tier").Preload("Attendee").
		Where("ticket_code = ?", code).First(&ticket).Error; err != nil {
		return nil, err
	}
	return &ticket, nil
}

func (r *ticketRepo) UpdateTicketStatus(ticketID uuid.UUID, status string, checkedInAt time.Time) error {
	return r.db.Model(&domain.Ticket{}).
		Where("ticket_id = ?", ticketID).
		Updates(map[string]interface{}{
			"status":         status,
			"checked_in_at": checkedInAt,
			"updated_at":     time.Now(),
		}).Error
}
