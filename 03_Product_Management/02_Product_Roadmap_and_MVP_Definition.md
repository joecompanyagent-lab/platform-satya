# Product Roadmap & MVP Definition

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-PRD-002 |
| **Title** | Product Roadmap and MVP Definition Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Product Management Office |
| **Author** | Senior Product Manager |
| **Reviewer** | Technical Steering Committee, Chief Architect |
| **Approver** | Head of Product |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Executive Sponsors, Product Managers, Engineering Team, Stakeholders |
| **Dependencies** | [DOC-SATYA-PRD-001](./01_Product_Requirement_Document_PRD.md) |

---

## 1. MVP (Minimum Viable Product) Scope

MVP Platform Satya berfokus pada kapabilitas inti operasional (*Core Operating Capability*) untuk memastikan acara dapat berjalan lancar tanpa hambatan teknis:

```mermaid
mindmap
  root((Satya MVP Scope))
    Phase 1 Core Engine
      Dynamic Event Setup
      Self-Service Registration
      Instant QR E-Ticket Delivery
    Phase 1 Access Control
      Mobile Scanner App
      Offline Validation Engine
      Auto Badge Printing
    Phase 1 Command Hub
      Real-Time Occupancy Dashboard
      Basic Incident Escalation
```

### In-MVP vs Out-of-MVP Matrix:

| Feature / Capability | In MVP (Q3 2026) | Release v1.5 (Q4 2026) | Release v2.0 (Q1 2027) |
| :--- | :---: | :---: | :---: |
| **Event Builder & Registration** | ✅ | ✅ | ✅ |
| **Offline Scanner App** | ✅ | ✅ | ✅ |
| **Realtime Command Center** | ✅ (Basic) | ✅ (Advanced) | ✅ (Predictive) |
| **AI Schedule & Logistics Opt.** | ❌ | ✅ | ✅ |
| **Multilingual Support** | ❌ | ✅ | ✅ |
| **Biometric Face Recognition Gate** | ❌ | ❌ | ✅ |

---

## 2. Strategic Product Roadmap Timeline

```mermaid
gantt
    title Product Roadmap Platform Satya (2026 - 2027)
    dateFormat  YYYY-MM
    section Phase 1: MVP Core
    Core Infrastructure & Auth       :done,    des1, 2026-08, 2026-09
    Registration & Mobile Scanner    :active,  des2, 2026-09, 2026-10
    MVP Launch & Hard Testing        :         des3, 2026-10, 2026-11
    section Phase 2: Intelligence & Fin
    Finance Ledger & Approval        :         des4, 2026-11, 2026-12
    AI Logistics & Smart Schedule    :         des5, 2026-12, 2027-01
    section Phase 3: Enterprise Scale
    Biometric Gate & Multi-tenant    :         des6, 2027-01, 2027-03
```

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior Product Manager | Initial Roadmap & MVP Definition |
