# Environment Configuration & Secrets Management Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-DEV-005 |
| **Title** | Environment Configuration and Secrets Management Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | DevOps & Security Squad |
| **Author** | Senior DevOps Engineer |
| **Reviewer** | Lead Security Engineer, Solution Architect |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Software Developers, DevOps Engineers, Security Engineers, SREs |
| **Dependencies** | [DOC-SATYA-SEC-003](./../10_Security/03_Encryption_Audit_Trail_and_Logging.md) |

---

## 1. Environment Topology Matrix

Platform Satya menyediakan 4 tingkatan environment terisolasi:

| Environment | Purpose | Infrastructure Scope | Data Persistence | Access Level |
| :--- | :--- | :--- | :--- | :--- |
| **Local (DEV)** | Pengujian fitur lokal developer. | Docker Compose on Local Machine. | Seed Mock Data. | Developer Local. |
| **Development (DEV-CLOUD)**| Automated Integration Testing. | Single Node K8s Cluster. | Synthetic Test Data. | Internal Engineering. |
| **Staging (STG)** | Mirroring Production for Dry-run & UAT. | Multi-AZ K8s Cluster (1:1 Production Config). | Anonymized Prod Copy Data. | QA, PM, UAT Stakeholders. |
| **Production (PROD)** | Live Event Operations. | Enterprise Isolated Multi-AZ VPC K8s. | Real Live Production DB. | Restrictive (DevOps On-call via Break-glass). |

---

## 2. Secrets Management Architecture (HashiCorp Vault / AWS Secrets Manager)

Dilarang keras menyimpan password, secret key, atau token dalam repository git (`.env` files di-ignore via `.gitignore`).

```mermaid
flowchart LR
    K8sPod[Kubernetes Pod - Application] -->|External Secrets Operator| Vault[HashiCorp Vault / AWS Secrets Mgr]
    Vault -->|Inject Dynamic Secret| K8sPod
```

* **Inject Mechanism**: App membaca konfigurasi melalui **Environment Variables** yang di-inject saat container startup oleh Kubernetes *External Secrets Operator (ESO)* dari HashiCorp Vault.

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior DevOps Engineer | Baseline Secrets Management Specification |
