-- PostgreSQL Migration Up Script for Multi-Tenancy & Governance Engine (Phase 2)

-- Table: tenants (Multi-Tenancy Master)
CREATE TABLE IF NOT EXISTS tenants (
    tenant_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_name VARCHAR(255) NOT NULL,
    tenant_code VARCHAR(50) NOT NULL UNIQUE,
    province_code VARCHAR(10),
    regency_code VARCHAR(10),
    district_code VARCHAR(10),
    village_code VARCHAR(10),
    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Table: tenant_subscriptions (SaaS Subscription Tiers: BASIC, PRO, ENTERPRISE)
CREATE TABLE IF NOT EXISTS tenant_subscriptions (
    subscription_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    plan_tier VARCHAR(50) NOT NULL DEFAULT 'BASIC',
    max_users INT NOT NULL DEFAULT 5,
    ai_token_quota INT NOT NULL DEFAULT 10000,
    ai_tokens_used INT NOT NULL DEFAULT 0,
    starts_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMPTZ NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Table: ref_tenant_feature_flags (Dynamic ON/OFF Feature Toggling)
CREATE TABLE IF NOT EXISTS ref_tenant_feature_flags (
    flag_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    feature_key VARCHAR(100) NOT NULL,
    is_enabled BOOLEAN NOT NULL DEFAULT FALSE,
    description TEXT,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_tenant_feature UNIQUE (tenant_id, feature_key)
);

-- Table: sys_custom_entities (Dynamic JSONB EAV Metamodel)
CREATE TABLE IF NOT EXISTS sys_custom_entities (
    entity_id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id UUID NOT NULL REFERENCES tenants(tenant_id) ON DELETE CASCADE,
    entity_type VARCHAR(100) NOT NULL,
    schema_definition JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uq_tenant_entity_type UNIQUE (tenant_id, entity_type)
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_tenant_flags ON ref_tenant_feature_flags(tenant_id, feature_key);
CREATE INDEX IF NOT EXISTS idx_custom_entities ON sys_custom_entities(tenant_id, entity_type);
