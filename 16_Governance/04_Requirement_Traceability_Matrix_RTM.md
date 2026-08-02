# Requirement Traceability Matrix (RTM)

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-GOV-004 |
| **Title** | Requirement Traceability Matrix Specification |
| **Version** | 1.4.0 |
| **Status** | Approved |
| **Owner** | Quality Assurance & Governance Squad |
| **Author** | Lead Requirements Engineer |
| **Reviewer** | Lead QA, Solution Architect, Product Manager |
| **Approver** | Head of Engineering |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | All Engineering Roles, Auditors, Product Managers, QA Leads |
| **Dependencies** | All Phase Artefacts (01 through 15) |

---

## 1. Master Requirement Traceability Matrix (RTM)

RTM ini menghubungkan secara presisi seluruh alur pengembangan dari **Kebutuhan Bisnis (BRD)** -> **Spesifikasi Sistem (SRS)** -> **Desain Arsitektur / DB** -> **Modul API / Kode** -> **Test Case QA**:

| Business Req ID (BRD) | System Req ID (SRS) | Solution Component / DB Entity | API Endpoint / Code Module | QA Test Case ID | Release Status |
| :--- | :--- | :--- | :--- | :--- | :---: |
| **BR-EVT-001** (Event Mgt) | **FR-EVT-01** | `events`, `ticket_tiers` | `POST /v1/events` | `TC-EVT-001` | Approved |
| **BR-REG-002** (Registration) | **FR-REG-01** | `attendees`, `tickets` | `POST /v1/register` | `TC-REG-001` | Approved |
| **BR-ACC-003** (Access Control)| **FR-ACC-01** | `checkin_logs`, SQLite Local | `POST /v1/scan/verify` | `TC-SCAN-001` | Approved |
| **BR-FIN-004** (Finance Ledger) | **FR-FIN-01** | `financial_ledger` | `POST /v1/finance/approve` | `TC-FIN-001` | Approved |
| **BR-CMD-005** (Command Center)| **FR-CMD-01** | Redis PubSub, ClickHouse | `WSS /v1/command-hub` | `TC-CMD-001` | Approved |
| **BR-AI-007** (Content Co-Pilot)| **FR-AI-04** | Satya AI Engine / WebP | `POST /v1/ai/generate-article`<br>`POST /v1/ai/optimize-image` | `TC-AI-004` | Approved |
| **BR-GOV-007** (SPBE/SDI) | **FR-GOV-01** | `ref_villages`, `government_agencies` | `GET /v1/regions/villages` | `TC-GOV-001` | Approved |
| **BR-PUB-008** (Public Service)| **FR-PUB-01** | `public_services`, `public_disclosures` | `GET /v1/services`<br>`POST /v1/ai/route-complaint` | `TC-PUB-001` | Approved |
| **BR-AST-009** (Village Assets)| **FR-AST-01** | `village_assets` | `GET /v1/assets`<br>`POST /v1/assets` | `TC-AST-001` | Approved |
| **BR-HLT-010** (Stunting Tracker)|**FR-HLT-01** | `posyandu_records` | `POST /v1/posyandu/records` | `TC-HLT-001` | Approved |
| **BR-DIS-011** (Disaster Mgt) | **FR-DIS-01** | `disaster_events`, `disaster_shelters_and_logistics` | `POST /v1/disasters/events`<br>`GET /v1/disasters/shelters` | `TC-DIS-001` | Approved |

---

## 2. Traceability Verification Rule

* **Zero Unmapped Requirements**: Setiap fitur dalam kode wajib terikat pada minimal 1 `System Req ID` dan 1 `QA Test Case ID`. Kode tanpa RTM mapping akan ditolak otomatis oleh PR Linter.

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Lead Requirements Engineer | Baseline Requirement Traceability Matrix (RTM) |
| 1.1.0 | 2026-08-02 | Quality Assurance & Governance | Embedded RTM Traceability for PRD-FEAT-004 AI Content & Media Co-Pilot |
| 1.2.0 | 2026-08-02 | Quality Assurance & Governance | Embedded RTM Traceability for BR-GOV-007 (SPBE/SDI) & BR-PUB-008 (Public Service AI) |
| 1.3.0 | 2026-08-02 | Quality Assurance & Governance | Embedded RTM Traceability for BR-AST-009 (Village Assets) & BR-HLT-010 (Posyandu Stunting Tracker) |
| 1.4.0 | 2026-08-02 | Quality Assurance & Governance | Embedded RTM Traceability for BR-DIS-011 (Disaster Management - UU 24/2007) |
