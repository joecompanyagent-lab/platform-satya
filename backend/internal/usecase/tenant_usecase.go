package usecase

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/santhosh-tekuri/jsonschema/v5"
	"github.com/satya-platform/satya-backend/internal/domain"
)

type TenantUseCase struct {
	tenantRepo domain.TenantRepository
}

func NewTenantUseCase(tenantRepo domain.TenantRepository) *TenantUseCase {
	return &TenantUseCase{
		tenantRepo: tenantRepo,
	}
}

// IsFeatureEnabled checks whether a feature flag is dynamically enabled for a tenant
func (u *TenantUseCase) IsFeatureEnabled(tenantID uuid.UUID, featureKey string) (bool, error) {
	flag, err := u.tenantRepo.GetFeatureFlag(tenantID, featureKey)
	if err != nil {
		// Default to disabled if flag is not found
		return false, nil
	}
	return flag.IsEnabled, nil
}

// CheckSubscriptionAndQuota verifies if tenant subscription is active and has sufficient AI token quota
func (u *TenantUseCase) CheckSubscriptionAndQuota(tenantID uuid.UUID, requiredTokens int) error {
	sub, err := u.tenantRepo.GetSubscription(tenantID)
	if err != nil {
		return errors.New("ERR_SUBSCRIPTION_NOT_FOUND: Tenant belum memiliki paket berlangganan")
	}

	if !sub.IsActive || time.Now().After(sub.ExpiresAt) {
		return errors.New("ERR_SUBSCRIPTION_EXPIRED: Masa berlaku berlangganan tenant telah berakhir")
	}

	if sub.AITokensUsed+requiredTokens > sub.AITokenQuota {
		return fmt.Errorf("ERR_AI_QUOTA_EXCEEDED: Token AI melebihi kuota paket (%d/%d Digunakan)", sub.AITokensUsed, sub.AITokenQuota)
	}

	return nil
}

// ValidateCustomEntityData validates dynamic JSONB entity payload against JSON Schema definition
func (u *TenantUseCase) ValidateCustomEntityData(tenantID uuid.UUID, entityType string, jsonData string) error {
	entity, err := u.tenantRepo.GetCustomEntity(tenantID, entityType)
	if err != nil {
		return fmt.Errorf("ERR_SCHEMA_NOT_FOUND: Schema JSONB untuk entitas '%s' tidak ditemukan", entityType)
	}

	// Compile JSON Schema validator
	compiler := jsonschema.NewCompiler()
	if err := compiler.AddResource("schema.json", strings.NewReader(entity.SchemaDefinition)); err != nil {
		return fmt.Errorf("ERR_INVALID_SCHEMA_DEF: Definisikan JSON Schema tidak valid: %v", err)
	}

	schema, err := compiler.Compile("schema.json")
	if err != nil {
		return fmt.Errorf("ERR_SCHEMA_COMPILE: Gagal mengompilasi schema JSON: %v", err)
	}

	var v interface{}
	if err := json.Unmarshal([]byte(jsonData), &v); err != nil {
		return fmt.Errorf("ERR_INVALID_JSON_DATA: Format data JSON tidak valid: %v", err)
	}

	if err := schema.Validate(v); err != nil {
		return fmt.Errorf("ERR_SCHEMA_VALIDATION_FAILED: Data tidak sesuai dengan skema JSONB SPBE: %v", err)
	}

	return nil
}
