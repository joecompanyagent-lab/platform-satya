# Risk Register, Assumption Log, and Constraints Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-DISC-006 |
| **Title** | Risk Register, Assumption Log, and Constraint Specification |
| **Version** | 1.2.0 |
| **Status** | Approved |
| **Owner** | Governance & Risk Committee |
| **Author** | Risk & Compliance Specialist |
| **Reviewer** | Technical Program Manager, Lead Architect |
| **Approver** | Chief Technology Officer |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Project Managers, Architects, Security Team, Operations Leads |
| **Dependencies** | [DOC-SATYA-DISC-001](./01_Product_Vision_and_Business_Goals.md) |

---

## 1. Master Risk Register Matrix

| Risk ID | Category | Risk Description | Prob. | Impact | Level | Mitigation Strategy | Risk Owner |
| :--- | :--- | :--- | :---: | :---: | :---: | :--- | :--- |
| **RSK-TEC-01** | Technical | Data Race & Conflict saat Offline Sync local SQLite ke cloud. | High | Critical | **CRITICAL** | Timestamp nanodetik + SHA-256 Hash Deduplication Index. | Mobile Architect |
| **RSK-REG-01** | Compliance | Kebocoran Data PII melanggar UU No. 27/2022 (UU PDP). | Low | Critical | **HIGH** | Enkripsi AES-256-GCM at-rest/in-transit + Anonymization 90 hari. | Security Officer / DPO |
| **RSK-REG-02** | Compliance | Desinkronisasi Kode Wilayah Kemendagri (Permendagri 58/2021). | Medium | High | **HIGH** | Automated Cron Sync bulanan API Kemendagri Master Data. | Data Architect |
| **RSK-OPS-01** | Operational| Kegagalan koneksi jaringan venue saat peak entry check-in. | High | High | **HIGH** | Offline-First PWA Storage (SQLite) 100% independen dari internet. | Lead SRE / Field Lead |
| **RSK-OPS-02** | Operational| Pemadaman Listrik Area (Blackout) & Daya Perangkat Habis. | High | High | **HIGH** | PWA Low-Power Mode + Powerbank 20,000mAh & Mini-UPS Per Gate. | Operations Lead |
| **RSK-SEC-01** | Security | Replay Attack / Screenshot QR Code Tiket. | High | High | **HIGH** | Dynamic HMAC-SHA256 Refresh 30-detik pada QR Pass. | Security Engineer |
| **RSK-SEC-02** | Security | Pencurian / Modifikasi Perangkat Scanner Fisik. | Medium | High | **HIGH** | Enkripsi SQLite Local DB dengan SQLCipher (AES-256). | Security Officer |
| **RSK-ORG-01** | Organisasi | Resistensi Perubahan & Rendahnya Literasi Digital Petugas. | High | High | **HIGH** | UI/UX Ultra-Simpel (2-Click) + Program Sertifikasi H-7. | Change Mgt Lead |
| **RSK-ORG-02** | Politik | Transisi Kepemimpinan Politik / Kepala Daerah Pasca Pilkada. | High | High | **HIGH** | Penguncian platform via Peraturan Daerah (Perda/Perdes). | Legal & Compliance Lead |
| **RSK-AI-01** | AI Governance| Hallucination AI OCR pada validasi struk keuangan. | Medium | High | **HIGH** | Human-In-The-Loop (HITL) approval jika confidence < 85%. | Lead AI Architect |

---

## 2. Assumption Log

1. **ASM-001**: Perangkat mobile scanner panitia berbasis Android minimal OS version 10+ atau iOS version 15+.
2. **ASM-002**: Pihak venue menyediakan dedicated local Wi-Fi router untuk sinkronisasi lokal antar perangkat scanner.
3. **ASM-003**: Regulasi perlindungan data lokal mengizinkan penyimpanan cloud berlokasi di pusat data dalam negeri (Indonesia Data Center).
4. **ASM-004**: Pemerintah Daerah / Desa menyediakan jaringan internet terhubung untuk sinkronisasi SIPD & Satu Data Indonesia.

---

## 3. Constraint Register

```mermaid
graph LR
    A[Project Constraints] --> B[Technical Constraints]
    A --> C[Regulatory Constraints]
    A --> D[Timeline & Budget Constraints]
    
    B --> B1[Sub-second latency P95 <= 200ms]
    B --> B2[Zero Data Loss during offline sync]
    C --> C1[Kepatuhan UU PDP No 27/2022 & Permendagri 58/2021]
    D --> D1[Hard launch Target Q4 2026]
```

* **CON-001 (Regulatory)**: Harus memenuhi Kepatuhan UU PDP No. 27 Tahun 2022 & Kode Wilayah Permendagri No. 58 Tahun 2021.
* **CON-002 (Technical)**: Penggunaan lisensi software open-source wajib berbasis permissive licenses (MIT, Apache 2.0, BSD).
* **CON-003 (Budgetary)**: Biaya infrastruktur bulanan cloud tidak boleh melebihi cap operasional teralokasi ($5,000/bulan pada fase baseline).

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Risk Specialist | Initial Risk, Assumption & Constraint Log |
| 1.1.0 | 2026-08-02 | Governance & Risk Committee | Embedded Master Risk Analysis across SPBE, UU PDP & Offline Sync |
| 1.2.0 | 2026-08-02 | Risk Specialist | Added Organizational, Political, Hardware Theft, and Blackout Power Failure Risks |
