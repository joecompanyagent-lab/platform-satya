package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/satya-platform/satya-backend/internal/domain"
	"github.com/satya-platform/satya-backend/internal/usecase"
)

type mockTenantRepo struct {
	tenants       map[uuid.UUID]*domain.Tenant
	subscriptions map[uuid.UUID]*domain.TenantSubscription
	featureFlags  map[string]*domain.TenantFeatureFlag
	customSchemas map[string]*domain.CustomEntity
}

func (m *mockTenantRepo) CreateTenant(tenant *domain.Tenant) error {
	m.tenants[tenant.TenantID] = tenant
	return nil
}

func (m *mockTenantRepo) FindTenantByID(tenantID uuid.UUID) (*domain.Tenant, error) {
	if t, ok := m.tenants[tenantID]; ok {
		return t, nil
	}
	return nil, errors.New("tenant not found")
}

func (m *mockTenantRepo) GetSubscription(tenantID uuid.UUID) (*domain.TenantSubscription, error) {
	if s, ok := m.subscriptions[tenantID]; ok {
		return s, nil
	}
	return nil, errors.New("subscription not found")
}

func (m *mockTenantRepo) GetFeatureFlag(tenantID uuid.UUID, featureKey string) (*domain.TenantFeatureFlag, error) {
	key := tenantID.String() + ":" + featureKey
	if f, ok := m.featureFlags[key]; ok {
		return f, nil
	}
	return nil, errors.New("feature flag not found")
}

func (m *mockTenantRepo) SetFeatureFlag(flag *domain.TenantFeatureFlag) error {
	key := flag.TenantID.String() + ":" + flag.FeatureKey
	m.featureFlags[key] = flag
	return nil
}

func (m *mockTenantRepo) GetCustomEntity(tenantID uuid.UUID, entityType string) (*domain.CustomEntity, error) {
	key := tenantID.String() + ":" + entityType
	if c, ok := m.customSchemas[key]; ok {
		return c, nil
	}
	return nil, errors.New("custom entity schema not found")
}

func (m *mockTenantRepo) SaveCustomEntity(entity *domain.CustomEntity) error {
	key := entity.TenantID.String() + ":" + entity.EntityType
	m.customSchemas[key] = entity
	return nil
}

func TestTenantUseCase_IsFeatureEnabled(t *testing.T) {
	tenantID := uuid.New()
	featureKey := "MODULE_POSYANDU_STUNTING"

	flag := &domain.TenantFeatureFlag{
		FlagID:      uuid.New(),
		TenantID:    tenantID,
		FeatureKey:  featureKey,
		IsEnabled:   true,
		Description: "Posyandu Stunting Module Flag",
	}

	mockRepo := &mockTenantRepo{
		featureFlags: map[string]*domain.TenantFeatureFlag{
			tenantID.String() + ":" + featureKey: flag,
		},
	}

	uc := usecase.NewTenantUseCase(mockRepo)

	enabled, err := uc.IsFeatureEnabled(tenantID, featureKey)
	if err != nil {
		t.Fatalf("Unexpected error checking feature flag: %v", err)
	}

	if !enabled {
		t.Errorf("Expected feature '%s' to be enabled", featureKey)
	}

	disabled, _ := uc.IsFeatureEnabled(tenantID, "MODULE_UNKNOWN")
	if disabled {
		t.Errorf("Expected unknown feature flag to be disabled by default")
	}
}

func TestTenantUseCase_CheckSubscriptionAndQuota(t *testing.T) {
	tenantID := uuid.New()

	sub := &domain.TenantSubscription{
		SubscriptionID: uuid.New(),
		TenantID:       tenantID,
		PlanTier:       "PRO",
		MaxUsers:       10,
		AITokenQuota:   50000,
		AITokensUsed:   10000,
		ExpiresAt:      time.Now().Add(30 * 24 * time.Hour),
		IsActive:       true,
	}

	mockRepo := &mockTenantRepo{
		subscriptions: map[uuid.UUID]*domain.TenantSubscription{
			tenantID: sub,
		},
	}

	uc := usecase.NewTenantUseCase(mockRepo)

	// Valid quota check
	err := uc.CheckSubscriptionAndQuota(tenantID, 5000)
	if err != nil {
		t.Errorf("Expected quota check to pass, got: %v", err)
	}

	// Exceeded quota check
	errExceeded := uc.CheckSubscriptionAndQuota(tenantID, 50000)
	if errExceeded == nil {
		t.Errorf("Expected error when AI quota is exceeded")
	}
}

func TestTenantUseCase_ValidateCustomEntityData(t *testing.T) {
	tenantID := uuid.New()
	entityType := "posyandu_record"

	schemaJSON := `{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type": "object",
		"properties": {
			"child_name": { "type": "string" },
			"weight_kg": { "type": "number" },
			"height_cm": { "type": "number" }
		},
		"required": ["child_name", "weight_kg", "height_cm"]
	}`

	entity := &domain.CustomEntity{
		EntityID:         uuid.New(),
		TenantID:         tenantID,
		EntityType:       entityType,
		SchemaDefinition: schemaJSON,
	}

	mockRepo := &mockTenantRepo{
		customSchemas: map[string]*domain.CustomEntity{
			tenantID.String() + ":" + entityType: entity,
		},
	}

	uc := usecase.NewTenantUseCase(mockRepo)

	// 1. Valid JSON payload
	validJSON := `{"child_name": "Aditya Permana", "weight_kg": 12.5, "height_cm": 85.0}`
	if err := uc.ValidateCustomEntityData(tenantID, entityType, validJSON); err != nil {
		t.Errorf("Expected valid JSON to pass schema validation, got error: %v", err)
	}

	// 2. Invalid JSON payload (missing height_cm required field)
	invalidJSON := `{"child_name": "Aditya Permana", "weight_kg": 12.5}`
	if err := uc.ValidateCustomEntityData(tenantID, entityType, invalidJSON); err == nil {
		t.Errorf("Expected invalid JSON payload to fail schema validation")
	}
}
