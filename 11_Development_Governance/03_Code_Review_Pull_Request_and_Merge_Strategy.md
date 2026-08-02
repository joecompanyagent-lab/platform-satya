# Code Review, Pull Request, & Merge Strategy Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-DEV-003 |
| **Title** | Code Review, Pull Request, and Merge Strategy Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Engineering Governance Board |
| **Author** | Lead Software Architect |
| **Reviewer** | Tech Leads, QA Leads |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | All Software Engineers, Tech Leads, QA Testers |
| **Dependencies** | [DOC-SATYA-DEV-001](./01_Development_Workflow_and_Git_Strategy.md) |

---

## 1. Pull Request (PR) Requirements & Gates

Sebuah Pull Request hanya dapat di-merge ke branch `main` jika memenuhi seluruh **Hard Gates** berikut:

```mermaid
graph LR
    PRSubmit[PR Submitted] --> Gate1[CI Build Pass]
    Gate1 --> Gate2[Unit Test Coverage >= 85%]
    Gate2 --> Gate3[SonarQube Vulnerabilities = 0]
    Gate3 --> Gate4[2x Peer Code Review Approvals]
    Gate4 --> MergeReady[Squash and Merge to Main]
```

---

## 2. Code Review SLA & Checklist

* **SLA Review**: Peer reviewer wajib memberikan feedback / approval dalam waktu **< 4 jam kerja** sejak PR di-assign.
* **Code Review Checklist**:
  - [ ] **Functionality**: Apakah kode memenuhi Acceptance Criteria Jira Ticket?
  - [ ] **Security**: Bebas dari SQL Injection, Hardcoded Secrets, dan Unhandled Errors.
  - [ ] **Performance**: Kueri N+1 teridentifikasi & tidak ada memory leak.
  - [ ] **Testability**: Unit test mencakup *Happy Path* dan *Edge Cases*.

---

## 3. Merge Strategy Standard

* **Default Strategy**: **Squash and Merge**. Seluruh commit perjalanan di feature branch digabungkan menjadi 1 commit bersih pada branch `main` untuk menjaga riwayat log git yang rapi dan traceable.

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Lead Software Architect | Baseline PR & Merge Strategy Specification |
