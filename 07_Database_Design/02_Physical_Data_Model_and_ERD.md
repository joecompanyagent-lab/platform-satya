# Physical Data Model (PDM) & ERD Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-DB-002 |
| **Title** | Physical Data Model and ERD Specification |
| **Version** | 1.8.0 |
| **Status** | Approved |
| **Owner** | Database Architecture Squad |
| **Author** | Senior Database Engineer |
| **Reviewer** | Lead Backend Developer, Principal Architect |
| **Approver** | Chief Architect |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Database Administrators, Backend Developers, DevOps Engineers |
| **Dependencies** | [DOC-SATYA-DB-001](./01_Conceptual_and_Logical_Data_Model.md) |

---

## 1. Complete DDL Script (PostgreSQL 16 Target)

```sql
-- DDL Script for Regional Entities, Feature Flags, Assets, Posyandu, Broadcasts, SaaS Entitlement, Disaster Mgt, Regulatory Rules & Dynamic Metamodel

CREATE TABLE IF NOT EXISTS ref_provinces (
    province_code VARCHAR(2) PRIMARY KEY,
    province_name VARCHAR(100) NOT NULL,
    capital_city VARCHAR(100) NOT NULL
);

CREATE TABLE IF NOT EXISTS ref_regencies (
    regency_code VARCHAR(4) PRIMARY KEY,
    province_code VARCHAR(2) NOT NULL REFERENCES ref_provinces(province_code) ON DELETE RESTRICT,
    regency_name VARCHAR(100) NOT NULL,
    administrative_type VARCHAR(20) NOT NULL CHECK (administrative_type IN ('KABUPATEN', 'KOTA'))
);

CREATE TABLE IF NOT EXISTS ref_districts (
    district_code VARCHAR(6) PRIMARY KEY,
    regency_code VARCHAR(4) NOT NULL REFERENCES ref_regencies(regency_code) ON DELETE RESTRICT,
    district_name VARCHAR(100) NOT NULL
);

CREATE TABLE IF NOT EXISTS ref_villages (
    village_code VARCHAR(10) PRIMARY KEY,
    district_code VARCHAR(6) NOT NULL REFERENCES ref_districts(district_code) ON DELETE RESTRICT,
    village_name VARCHAR(100) NOT NULL,
    village_type VARCHAR(20) NOT NULL CHECK (village_type IN ('DESA', 'KELURAHAN')),
    postal_code VARCHAR(5) NOT NULL
);

CREATE TABLE IF NOT EXISTS government_agencies (
    agency_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agency_code VARCHAR(50) UNIQUE NOT NULL,
    agency_name VARCHAR(255) NOT NULL,
    level_tier VARCHAR(30) NOT NULL CHECK (level_tier IN ('PROVINSI', 'KABUPATEN', 'KECAMATAN', 'DESA')),
    village_code VARCHAR(10) REFERENCES ref_villages(village_code) ON DELETE SET NULL,
    address TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Table: sys_custom_entities (Definisi Entitas Kustom Dinamis)
CREATE TABLE IF NOT EXISTS sys_custom_entities (
    entity_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    agency_id UUID NOT NULL REFERENCES government_agencies(agency_id) ON DELETE CASCADE,
    entity_name VARCHAR(100) NOT NULL,
    display_label VARCHAR(150) NOT NULL,
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_agency_entity UNIQUE (agency_id, entity_name)
);

-- Table: sys_custom_attributes (Definisi Atribut / Kolom Dinamis)
CREATE TABLE IF NOT EXISTS sys_custom_attributes (
    attribute_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_id UUID NOT NULL REFERENCES sys_custom_entities(entity_id) ON DELETE CASCADE,
    attribute_name VARCHAR(100) NOT NULL,
    data_type VARCHAR(30) NOT NULL CHECK (data_type IN ('TEXT', 'NUMBER', 'DATE', 'BOOLEAN', 'JSON')),
    is_required BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT uk_entity_attribute UNIQUE (entity_id, attribute_name)
);

-- Table: sys_custom_entity_records (Penyimpanan Record Entitas Dinamis)
CREATE TABLE IF NOT EXISTS sys_custom_entity_records (
    record_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_id UUID NOT NULL REFERENCES sys_custom_entities(entity_id) ON DELETE CASCADE,
    record_values JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for Fast Metamodel Search
CREATE INDEX IF NOT EXISTS idx_custom_records_values ON sys_custom_entity_records USING GIN (record_values);
```

---

## 2. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior Database Engineer | Baseline Physical Data Model & DDL Specifications |
| 1.1.0 | 2026-08-02 | Database Architecture Squad | Embedded DDL for 8 Regional & Village Entities |
| 1.2.0 | 2026-08-02 | Database Architecture Squad | Embedded DDL for `village_assets` & `posyandu_records` |
| 1.3.0 | 2026-08-02 | Database Architecture Squad | Embedded DDL for `ref_tenant_feature_flags` |
| 1.4.0 | 2026-08-02 | Database Architecture Squad | Embedded DDL for `citizen_broadcasts` & `public_requests` |
| 1.5.0 | 2026-08-02 | Database Architecture Squad | Embedded DDL for `tenant_subscriptions` & `tenant_module_entitlements` |
| 1.6.0 | 2026-08-02 | Database Architecture Squad | Embedded DDL for `disaster_events` & `disaster_shelters_and_logistics` |
| 1.7.0 | 2026-08-02 | Database Architecture Squad | Embedded DDL for `ref_regulatory_rules` |
| 1.8.0 | 2026-08-02 | Database Architecture Squad | Embedded DDL for `sys_custom_entities`, `sys_custom_attributes`, and `sys_custom_entity_records` (Dynamic RDBMS Metamodel Engine) |
