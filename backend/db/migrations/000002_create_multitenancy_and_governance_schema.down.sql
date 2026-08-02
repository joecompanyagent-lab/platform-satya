-- PostgreSQL Migration Down Script for Multi-Tenancy & Governance Engine (Phase 2)

DROP TABLE IF EXISTS sys_custom_entities;
DROP TABLE IF EXISTS ref_tenant_feature_flags;
DROP TABLE IF EXISTS tenant_subscriptions;
DROP TABLE IF EXISTS tenants;
