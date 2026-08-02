# Platform Satya — Master SDLC Documentation Suite (17 Phases)

**Single Source of Truth (SSOT)** Dokumentasi Software Development Life Cycle (SDLC) untuk **Platform Satya** (Platform Terpadu Manajemen Acara, Operasional Keunggulan, Tata Kelola SPBE, SIPD, & Sistem Informasi Desa).

---

## 📚 Master Index Repositori SDLC

| No | Folder Fase SDLC | Cakupan Dokumen Utama | Status Dokumen |
| :--- | :--- | :--- | :---: |
| 01 | **[01_Discovery](./01_Discovery/)** | Vision, Problem Statement, Stakeholder Mapping, As-Is/To-Be, Risk Register. | **FINAL (v1.2.0)** |
| 02 | **[02_Business_Analysis](./02_Business_Analysis/)** | BRD, Business Processes, Business Rules (`BR-MOD-001`), Personas, Gap Analysis. | **FINAL (v1.2.0)** |
| 03 | **[03_Product_Management](./03_Product_Management/)** | PRD (`PRD-FEAT-004` AI Co-Pilot), Roadmap, MoSCoW Feature Catalog, Release Plan. | **FINAL (v1.1.0)** |
| 04 | **[04_System_Analysis](./04_System_Analysis/)** | SRS, Use Cases, User Stories (Gherkin), Screen Spec (`SCR-ADM-02`), Data Spec. | **FINAL (v1.2.0)** |
| 05 | **[05_Enterprise_Architecture](./05_Enterprise_Architecture/)** | 4-Tier Governance Architecture, Application Tech Stack, Compliance Architecture. | **FINAL (v1.1.0)** |
| 06 | **[06_Solution_Architecture](./06_Solution_Architecture/)** | High-Level Architecture (HLA), Low-Level Architecture (LLA), System Diagrams. | **FINAL (v1.0.0)** |
| 07 | **[07_Database_Design](./07_Database_Design/)** | CDM/LDM, PDM ERD DDL (18 Tabel), Data Dictionary, Master Data Kemendagri. | **FINAL (v1.8.0)** |
| 08 | **[08_API_Design](./08_API_Design/)** | REST API Spec (`/ai/generate-article`, `/ai/optimize-image`), WebSocket, Auth JWT. | **FINAL (v1.1.0)** |
| 09 | **[09_UI_UX](./09_UI_UX/)** | Satya Design Tokens, Typography, Color Palette, Components, WCAG 2.1 AA. | **FINAL (v1.0.0)** |
| 10 | **[10_Security](./10_Security/)** | OWASP Top 10, RBAC, Enkripsi PII AES-256, Audit Trail, Backup & Disaster Recovery. | **FINAL (v1.0.0)** |
| 11 | **[11_Development_Governance](./11_Development_Governance/)** | Git Strategy, Commit Conventions, PR Guidelines, Monorepo Convention, Secrets. | **FINAL (v1.0.0)** |
| 12 | **[12_Quality_Assurance](./12_Quality_Assurance/)** | Test Strategy, Test Cases (Offline Scan, Anti-passback), k6 Load Testing, UAT. | **FINAL (v1.0.0)** |
| 13 | **[13_DevOps](./13_DevOps/)** | CI/CD Pipelines, Blue/Green Deployment Guide, Monitoring & Alerting. | **FINAL (v1.0.0)** |
| 14 | **[14_Operations](./14_Operations/)** | SOPs, Maintenance Checklists, Incident Management. | **FINAL (v1.0.0)** |
| 15 | **[15_Documentation](./15_Documentation/)** | Administrator Manual, Operator Manual, Installation Guide & FAQ. | **FINAL (v1.0.0)** |
| 16 | **[16_Governance](./16_Governance/)** | RACI Matrix, SLA & Approval Matrix, Change Management (CAB), Master RTM. | **FINAL (v1.4.0)** |
| 17 | **[17_AI_Governance](./17_AI_Governance/)** | Prompt Engineering Standards (Article & Image), AI Rules, Verification Checklists. | **FINAL (v1.1.0)** |

---

## 🏛️ Rincian Core Features & Modules Terintegrasi

1. **Golang Core Monorepo (`backend/`)**: Clean Architecture Go 1.22+ + PostgreSQL 16 + GORM/pgx + Docker Compose.
2. **Entitas Wilayah & Desa (Permendagri 58/2021)**: Kode Wilayah Kemendagri 10-digit (`ref_provinces`, `ref_regencies`, `ref_districts`, `ref_villages`).
3. **Pembedahan Isu Riil & Fitur AI Co-Pilot (`PRD-FEAT-004`)**: `Satya Writer AI` (5W+1H Bullets-to-Article), `Satya Media AI` (Auto-Lighting, Smart Crop, WebP Compress), & `Satya SEO AI` (Auto Meta Title & OpenGraph Cards).
4. **4 Modul Spesifik Administrasi Desa**: Manajemen Aset (`village_assets`), Posyandu Stunting (`posyandu_records`), Disaster Management (`disaster_events`), & Citizen Broadcast (`citizen_broadcasts`).
5. **Arsitektur Modular & Feature Flag Engine**: 100% Dynamic ON/OFF Feature Toggling per Tenant (`ref_tenant_feature_flags`).
6. **Model Berlangganan SaaS & Metering Token AI**: BASIC (Free), PRO (Rp 500k/mo), ENTERPRISE, & Metered AI Tokens (`tenant_subscriptions` & `tenant_module_entitlements`).
7. **Kerangka Adaptif Regulasi Terbaru**: Future-Proof Architecture berbasis Dynamic JSON Schema Engine & `ref_regulatory_rules`.
8. **Evolusi Skema RDBMS Tanpa Downtime**: Dynamic JSONB EAV Metamodel (`sys_custom_entities`) & SOP Expand-and-Contract DDL Migration.
