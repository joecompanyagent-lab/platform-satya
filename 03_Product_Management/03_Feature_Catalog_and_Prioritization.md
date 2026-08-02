# Feature Catalog & Prioritization Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-PRD-003 |
| **Title** | Feature Catalog and Prioritization Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Product Management Office |
| **Author** | Product Operations Specialist |
| **Reviewer** | Technical Program Manager, Lead Architect |
| **Approver** | Head of Product |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Product Managers, Engineering Managers, Tech Leads, Business Analysts |
| **Dependencies** | [DOC-SATYA-PRD-001](./01_Product_Requirement_Document_PRD.md) |

---

## 1. Prioritization Framework (RICE Scoring)

Penetapan prioritas fitur menggunakan metodologi **RICE Score**:
$$\text{RICE Score} = \frac{\text{Reach} \times \text{Impact} \times \text{Confidence}}{\text{Effort}}$$

* **Reach**: Jumlah pengguna terdampak per bulan (1 - 10.000+).
* **Impact**: Tingkat dampak ke efisiensi operasional (0.25 = Minimal, 3 = Masif).
* **Confidence**: Persentase kepastian data & kebutuhan (50% = Rendah, 100% = Tinggi).
* **Effort**: Estimasi beban kerja Person-Months (PM).

---

## 2. Feature Catalog & RICE Evaluation

| Feature ID | Module / Name | Reach | Impact | Confidence | Effort (PM) | RICE Score | Priority Rank |
| :--- | :--- | :---: | :---: | :---: | :---: | :---: | :---: |
| **FT-001** | Offline Mobile Scanner | 10,000 | 3.0 | 100% | 2.0 | **15,000** | **P1 (Must Have)** |
| **FT-002** | Instant Registration & QR Pass | 50,000 | 2.5 | 100% | 1.5 | **83,333** | **P1 (Must Have)** |
| **FT-003** | Realtime Occupancy Dashboard | 500 | 3.0 | 90% | 1.0 | **1,350** | **P1 (Must Have)** |
| **FT-004** | Financial Ledger & Approval | 50 | 2.0 | 90% | 1.5 | **60** | **P2 (Should Have)** |
| **FT-005** | AI Logistics Recommendation | 20 | 1.5 | 70% | 2.5 | **8.4** | **P3 (Could Have)** |
| **FT-006** | Biometric Facial Check-in | 5,000 | 1.0 | 50% | 4.0 | **625** | **P4 (Won't Have Now)** |

---

## 3. MoSCoW Feature Categorization Matrix

```mermaid
quadrantChart
    title MoSCoW Feature Matrix Platform Satya
    x-axis Low Value / Impact --> High Value / Impact
    y-axis High Effort --> Low Effort
    quadrant-1 MUST HAVE (Quick & High Impact)
    quadrant-2 SHOULD HAVE (Strategic Investment)
    quadrant-3 COULD HAVE (Nice to Have)
    quadrant-4 WON'T HAVE (Low ROI / Complex)
    Instant QR Pass: [0.90, 0.85]
    Offline Scanner: [0.95, 0.70]
    Realtime Dashboard: [0.85, 0.80]
    Financial Ledger: [0.65, 0.50]
    AI Logistics: [0.45, 0.30]
    Biometric Face Gate: [0.30, 0.15]
```

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Product Operations | Initial RICE & MoSCoW Catalog |
