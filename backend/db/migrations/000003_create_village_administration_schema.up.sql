-- SQL Migration: 000003_create_village_administration_schema.up.sql

CREATE TABLE IF NOT EXISTS village_assets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    asset_code VARCHAR(64) NOT NULL UNIQUE,
    permendagri_code VARCHAR(64) NOT NULL,
    asset_name VARCHAR(255) NOT NULL,
    category VARCHAR(100) NOT NULL,
    acquisition_date DATE NOT NULL,
    acquisition_cost NUMERIC(15, 2) NOT NULL DEFAULT 0.00,
    current_value NUMERIC(15, 2) NOT NULL DEFAULT 0.00,
    condition VARCHAR(32) NOT NULL DEFAULT 'GOOD', -- GOOD, SLIGHTLY_DAMAGED, SEVERELY_DAMAGED
    location VARCHAR(255) NOT NULL,
    qr_code_signature VARCHAR(128) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_village_assets_tenant ON village_assets(tenant_id);
CREATE INDEX idx_village_assets_permendagri ON village_assets(permendagri_code);

CREATE TABLE IF NOT EXISTS posyandu_stunting_records (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    child_nik VARCHAR(16) NOT NULL,
    child_name VARCHAR(255) NOT NULL,
    date_of_birth DATE NOT NULL,
    gender VARCHAR(10) NOT NULL, -- MALE, FEMALE
    mother_name VARCHAR(255) NOT NULL,
    posyandu_name VARCHAR(100) NOT NULL,
    measurement_date DATE NOT NULL,
    age_in_months INT NOT NULL,
    height_cm NUMERIC(5, 2) NOT NULL,
    weight_kg NUMERIC(5, 2) NOT NULL,
    z_score_height_for_age NUMERIC(4, 2) NOT NULL,
    stunting_status VARCHAR(50) NOT NULL, -- SEVERELY_STUNTED, STUNTED, NORMAL, TALL
    nutrition_status VARCHAR(50) NOT NULL, -- SEVERE_MALNUTRITION, MALNUTRITION, NORMAL, OVERWEIGHT
    notes TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_posyandu_stunting_tenant ON posyandu_stunting_records(tenant_id);
CREATE INDEX idx_posyandu_stunting_nik ON posyandu_stunting_records(child_nik);

CREATE TABLE IF NOT EXISTS disaster_alerts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    event_title VARCHAR(255) NOT NULL,
    disaster_type VARCHAR(100) NOT NULL, -- FLOOD, EARTHQUAKE, LANDSLIDE, FIRE, OTHER
    severity_level VARCHAR(32) NOT NULL, -- ADVISORY, WARNING, CRITICAL, EMERGENCY
    location_description TEXT NOT NULL,
    hazard_zone_coordinates TEXT,
    evacuation_center VARCHAR(255),
    active BOOLEAN DEFAULT TRUE,
    triggered_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    resolved_at TIMESTAMP WITH TIME ZONE
);

CREATE INDEX idx_disaster_alerts_tenant ON disaster_alerts(tenant_id);

CREATE TABLE IF NOT EXISTS citizen_broadcasts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID NOT NULL,
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    channel VARCHAR(50) NOT NULL, -- WHATSAPP, SMS, NOTICE_BOARD, ALL
    recipient_group VARCHAR(100) NOT NULL, -- ALL_CITIZENS, RT_01, KEPALA_KELUARGA
    status VARCHAR(32) NOT NULL DEFAULT 'DRAFT', -- DRAFT, SENDING, SENT, FAILED
    sent_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_citizen_broadcasts_tenant ON citizen_broadcasts(tenant_id);
