# RACI & Ownership Matrix Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-GOV-001 |
| **Title** | RACI and Ownership Matrix Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Project Governance Office |
| **Author** | Program Governance Lead |
| **Reviewer** | Program Director, Lead Architect |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | All Project Roles, Executive Steering Committee |
| **Dependencies** | [DOC-SATYA-DISC-003](./../01_Discovery/03_Stakeholder_Mapping_and_Analysis.md) |

---

## 1. RACI Framework Definition

* **R (Responsible)**: Pihak yang melakukan pekerjaan teknis (*Doer*).
* **A (Accountable)**: Pihak yang memegang keputusan akhir dan tanggung jawab (*Owner*). Hanya 1 A per tugas.
* **C (Consulted)**: Pihak pakar yang dimintai masukan sebelum keputusan (*Advisor*).
* **I (Informed)**: Pihak yang menerima pembaruan informasi setelah keputusan dibuat (*Receiver*).

---

## 2. SDLC RACI Matrix across Key Tasks

| SDLC Task / Milestone | Product Mgr | Business Analyst | Solution Architect | Lead Dev | Lead QA | DevOps | CISO | Operations |
| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |
| **Business Requirements (BRD)** | A | R | C | I | I | I | C | C |
| **System Spec (SRS / Use Cases)**| C | R | A | C | C | I | I | I |
| **High/Low Level Architecture** | I | I | A | R | I | C | C | I |
| **Database & ERD Design** | I | I | A | R | I | I | C | I |
| **Feature Development Code** | I | I | C | A/R | I | I | I | I |
| **Security Penetration Test** | I | I | C | C | C | I | A/R | I |
| **Production CI/CD Deploy** | I | I | C | I | C | A/R | I | C |
| **On-Site Event Execution** | C | I | I | I | I | C | I | A/R |

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Program Governance Lead | Baseline RACI & Ownership Matrix |
