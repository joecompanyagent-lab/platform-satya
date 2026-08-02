package repository

import (
	"github.com/google/uuid"
	"github.com/satya-platform/satya-backend/internal/domain"
	"gorm.io/gorm"
)

type userRepo struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) domain.UserRepository {
	return &userRepo{db: db}
}

func (r *userRepo) Create(user *domain.UserAccount) error {
	return r.db.Create(user).Error
}

func (r *userRepo) FindByUsername(username string) (*domain.UserAccount, error) {
	var user domain.UserAccount
	if err := r.db.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepo) FindByID(id uuid.UUID) (*domain.UserAccount, error) {
	var user domain.UserAccount
	if err := r.db.Where("user_id = ?", id).First(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}
