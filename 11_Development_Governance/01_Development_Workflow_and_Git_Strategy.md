# Development Workflow & Git Strategy Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-DEV-001 |
| **Title** | Development Workflow and Git Strategy Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Engineering Governance Board |
| **Author** | Lead Software Architect |
| **Reviewer** | DevOps Lead, Engineering Managers |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | All Software Engineers, DevOps Engineers, QA Engineers, Scrum Masters |
| **Dependencies** | [DOC-SATYA-PRD-004](./../03_Product_Management/04_Release_Planning.md) |

---

## 1. Trunk-Based Development with Short-Lived Feature Branches

Platform Satya mengadopsi model **Trunk-Based Development** yang dimodifikasi dengan *Short-Lived Feature Branches* untuk menjaga laju integrasi cepat dan meminimalkan *merge hell*:

```mermaid
gitGraph
    commit id: "v1.0.0 (main)"
    branch feature/scan-offline
    checkout feature/scan-offline
    commit id: "feat: add sqlite scanner repo"
    commit id: "test: add scan unit tests"
    checkout main
    merge feature/scan-offline id: "PR #102 Merged"
    branch release/v1.1.0
    checkout release/v1.1.0
    commit id: "chore: bump version v1.1.0"
    checkout main
    merge release/v1.1.0 id: "Tag v1.1.0 Released"
```

---

## 2. Main Git Branches Governance

* **`main`**: Protected branch. Sumber kebenaran kode (*Source of Truth*). Setiap commit di `main` wajib lulus CI pipeline dan otomatis siap di-deploy ke environment Staging/Production.
* **`feature/*`**: Short-lived branch untuk pengembangan fitur baru. Maksimal durasi hidup branch: **2 hari kerja**.
* **`bugfix/*`**: Branch perbaikan bug non-kritis selama siklus sprint.
* **`hotfix/*`**: Branch perbaikan darurat bug kritis di Production yang langsung di-branch dari tag rilis `main`.

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Lead Software Architect | Baseline Development Workflow & Git Strategy |
