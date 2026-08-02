package domain

import (
	"time"

	"github.com/google/uuid"
)

type Tenant struct {
	TenantID     uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"tenant_id"`
	TenantName   string    `gorm:"type:varchar(255);not null" json:"tenant_name"`
	TenantCode   string    `gorm:"type:varchar(50);unique;not null" json:"tenant_code"`
	ProvinceCode string    `gorm:"type:varchar(10)" json:"province_code,omitempty"`
	RegencyCode  string    `gorm:"type:varchar(10)" json:"regency_code,omitempty"`
	DistrictCode string    `gorm:"type:varchar(10)" json:"district_code,omitempty"`
	VillageCode  string    `gorm:"type:varchar(10)" json:"village_code,omitempty"`
	Status       string    `gorm:"type:varchar(30);not null;default:'ACTIVE'" json:"status"`
	CreatedAt    time.Time `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt    time.Time `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (Tenant) TableName() string {
	return "tenants"
}

type TenantSubscription struct {
	SubscriptionID uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"subscription_id"`
	TenantID       uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
	PlanTier       string    `gorm:"type:varchar(50);not null;default:'BASIC'" json:"plan_tier"`
	MaxUsers       int       `gorm:"type:int;not null;default:5" json:"max_users"`
	AITokenQuota   int       `gorm:"type:int;not null;default:10000" json:"ai_token_quota"`
	AITokensUsed   int       `gorm:"type:int;not null;default:0" json:"ai_tokens_used"`
	StartsAt       time.Time `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"starts_at"`
	ExpiresAt      time.Time `gorm:"type:timestamptz;not null" json:"expires_at"`
	IsActive       bool      `gorm:"type:boolean;not null;default:true" json:"is_active"`
	CreatedAt      time.Time `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (TenantSubscription) TableName() string {
	return "tenant_subscriptions"
}

type TenantFeatureFlag struct {
	FlagID      uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"flag_id"`
	TenantID    uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
	FeatureKey  string    `gorm:"type:varchar(100);not null" json:"feature_key"`
	IsEnabled   bool      `gorm:"type:boolean;not null;default:false" json:"is_enabled"`
	Description string    `gorm:"type:text" json:"description,omitempty"`
	UpdatedAt   time.Time `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (TenantFeatureFlag) TableName() string {
	return "ref_tenant_feature_flags"
}

type CustomEntity struct {
	EntityID         uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"entity_id"`
	TenantID         uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
	EntityType       string    `gorm:"type:varchar(100);not null" json:"entity_type"`
	SchemaDefinition string    `gorm:"type:jsonb;not null" json:"schema_definition"`
	CreatedAt        time.Time `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt        time.Time `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (CustomEntity) TableName() string {
	return "sys_custom_entities"
}

type TenantRepository interface {
	CreateTenant(tenant *Tenant) error
	FindTenantByID(tenantID uuid.UUID) (*Tenant, error)
	GetSubscription(tenantID uuid.UUID) (*TenantSubscription, error)
	GetFeatureFlag(tenantID uuid.UUID, featureKey string) (*TenantFeatureFlag, error)
	SetFeatureFlag(flag *TenantFeatureFlag) error
	GetCustomEntity(tenantID uuid.UUID, entityType string) (*CustomEntity, error)
	SaveCustomEntity(entity *CustomEntity) error
}
