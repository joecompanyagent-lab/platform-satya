# Stakeholder Mapping & Analysis

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-DISC-003 |
| **Title** | Stakeholder Mapping and Analysis Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Project Management Office (PMO) |
| **Author** | Senior Business Analyst |
| **Reviewer** | Head of Product, Change Management Lead |
| **Approver** | Program Director |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Project Managers, Change Management, System Analysts, UI/UX Lead |
| **Dependencies** | [DOC-SATYA-DISC-001](./01_Product_Vision_and_Business_Goals.md) |

---

## 1. Stakeholder Classification Matrix

Stakeholder dikelompokkan ke dalam Power-Interest Grid (Mendelow Matrix):

```
 High Power  | [Keep Satisfied]                | [Manage Closely]
             | - Executive Sponsors / Steering | - Program Director
             | - Compliance & Security Officer | - Event Operations Lead
             |                                 | - Lead Architect
 ------------+---------------------------------+--------------------------------
 Low Power   | [Monitor Minimal Effort]        | [Keep Informed]
             | - External Vendors              | - Field Officers / Volunteers
             | - General Public / Spectators   | - Event Attendees / Delegates
             +---------------------------------+--------------------------------
             |           Low Interest          |          High Interest
```

---

## 2. Detailed Stakeholder Profiles

| Stakeholder Group | Key Responsibilities | Primary Needs / Expectations | Concerns / Risks | Engagement Strategy |
| :--- | :--- | :--- | :--- | :--- |
| **Executive Sponsor / Steering** | Keputusan strategis, alokasi budget. | Laporan ROI, ketaatan anggaran, ketiadaan insiden fatal. | Over-budget, reputasi buruk jika acara gagal. | Monthly Executive Steering Meeting & High-level KPI Dashboard. |
| **Event Operations Lead** | Komando operasional hari-H. | Control panel real-time, alert otomatis jika terjadi insiden. | Sistem down saat peak hour, pendaftaran antrean macet. | Weekly Working Group, Daily Standup during event prep. |
| **Field Officers / Volunteers** | Check-in peserta, penanganan logistik. | Mobile app yang cepat, simpel, dapat bekerja offline. | Aplikasi rumit, baterai boros, susah koneksi. | Hands-on Training Workshop & User Acceptance Testing. |
| **Delegates / Attendees** | Membeli tiket, hadir di venue, menerima sertifikat. | Pendaftaran instan, QR ticket lancar, jadwal transparan. | Kebocoran data pribadi, antrean panjang. | In-app feedback loop & Helpdesk Support. |
| **Security & Compliance Officer**| Audit keamanan & perlindungan data. | Kepatuhan PDP/GDPR, RBAC ketat, audit log lengkap. | Kebocoran data peserta, akses tanpa hak. | Bi-weekly Security Review & Penetration Testing Audit. |

---

## 3. Communication Plan Matrix

| Audience | Channel | Frequency | Format / Deliverable | Responsible Party |
| :--- | :--- | :--- | :--- | :--- |
| Executive Sponsors | Executive Board Meeting | Bi-Weekly | PDF Progress Deck & Executive Summary | Program Director |
| Product & Engineering | Jira / Slack / Teams | Daily | Standup & Kanban Board Sync | Technical Program Manager |
| End Users (Officers) | LMS / Live Training | Pre-Release | Interactive Training & User Guide | Change Management Lead |

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior Business Analyst | Baseline Stakeholder Mapping |
