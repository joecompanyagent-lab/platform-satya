package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserAccount struct {
	UserID       uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"user_id"`
	Username     string    `gorm:"type:varchar(100);unique;not null" json:"username"`
	Email        string    `gorm:"type:varchar(255);unique;not null" json:"email"`
	PasswordHash string    `gorm:"type:varchar(255);not null" json:"-"`
	FullName     string    `gorm:"type:varchar(150);not null" json:"full_name"`
	Role         string    `gorm:"type:varchar(50);not null;default:'FIELD_OFFICER'" json:"role"`
	IsActive     bool      `gorm:"type:boolean;not null;default:true" json:"is_active"`
	CreatedAt    time.Time `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt    time.Time `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (UserAccount) TableName() string {
	return "user_accounts"
}

type UserRepository interface {
	Create(user *UserAccount) error
	FindByUsername(username string) (*UserAccount, error)
	FindByID(id uuid.UUID) (*UserAccount, error)
}
