package repository

import (
	"github.com/google/uuid"
	"github.com/satya-platform/satya-backend/internal/domain"
	"gorm.io/gorm"
)

type eventRepo struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) domain.EventRepository {
	return &eventRepo{db: db}
}

func (r *eventRepo) CreateEvent(event *domain.Event) error {
	return r.db.Create(event).Error
}

func (r *eventRepo) FindEventByID(id uuid.UUID) (*domain.Event, error) {
	var event domain.Event
	if err := r.db.Preload("Tiers").Where("event_id = ?", id).First(&event).Error; err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *eventRepo) ListEvents() ([]domain.Event, error) {
	var events []domain.Event
	if err := r.db.Preload("Tiers").Order("start_time DESC").Find(&events).Error; err != nil {
		return nil, err
	}
	return events, nil
}

func (r *eventRepo) CreateTicketTier(tier *domain.TicketTier) error {
	return r.db.Create(tier).Error
}

func (r *eventRepo) FindTierByID(id uuid.UUID) (*domain.TicketTier, error) {
	var tier domain.TicketTier
	if err := r.db.Where("tier_id = ?", id).First(&tier).Error; err != nil {
		return nil, err
	}
	return &tier, nil
}
