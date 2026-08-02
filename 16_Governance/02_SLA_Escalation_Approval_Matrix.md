# SLA, Escalation, & Approval Matrix Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-GOV-002 |
| **Title** | SLA, Escalation, and Approval Matrix Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Service Excellence & Governance Squad |
| **Author** | Governance Manager |
| **Reviewer** | Operations Lead, SRE Lead |
| **Approver** | Program Director |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Project Managers, Operations Staff, Engineering Leads |
| **Dependencies** | [DOC-SATYA-GOV-001](./01_RACI_and_Ownership_Matrix.md) |

---

## 1. Service Level Agreement (SLA) Commitments

| Service Area | Metric Guarantee | Penalty Target | Operational Window |
| :--- | :--- | :--- | :--- |
| **Portal Registration API** | Uptime **99.9%** | Service Credit SLA | 24/7/365 |
| **Gate Scanner Validation API**| Uptime **99.99%** (P95 < 200ms) | Executive Escalation | Active Event Hours |
| **Offline Data Sync Queue** | Zero Data Loss (RPO < 1m) | Root Cause Analysis (RCA) | Post Scan Event Window |

---

## 2. Decision Approval Threshold Matrix

| Change / Action Scope | Value / Impact Threshold | Required Approval Chain |
| :--- | :--- | :--- |
| **Scope Creep / Extra Feature**| Cost > $2,000 OR Delay > 3 Days | Product Manager + CTO Approval |
| **Architecture Modification** | Cross-service impact | Solution Architect + Lead Architect |
| **Production Hotfix Deploy** | Emergency Critical Fix | Lead Dev + Lead SRE + CTO |
| **Financial Disbursement** | Expense > Rp 50.000.000 | Finance Manager + VP Finance + CTO |

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Governance Manager | Baseline SLA & Approval Matrix |
