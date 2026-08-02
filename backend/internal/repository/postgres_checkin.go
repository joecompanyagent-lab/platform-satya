package repository

import (
	"github.com/google/uuid"
	"github.com/satya-platform/satya-backend/internal/domain"
	"gorm.io/gorm"
)

type checkinRepo struct {
	db *gorm.DB
}

func NewCheckinRepository(db *gorm.DB) domain.CheckinRepository {
	return &checkinRepo{db: db}
}

func (r *checkinRepo) CreateLog(log *domain.CheckinLog) error {
	return r.db.Create(log).Error
}

func (r *checkinRepo) GetOccupancyCount(eventID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&domain.Ticket{}).
		Where("event_id = ? AND status = 'CHECKED_IN'", eventID).
		Count(&count).Error
	return count, err
}
