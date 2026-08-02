# Data Requirements Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-SYS-005 |
| **Title** | Data Requirements Specification |
| **Version** | 1.1.0 |
| **Status** | Approved |
| **Owner** | Data Architecture Squad |
| **Author** | Senior Data Analyst |
| **Reviewer** | Database Architect, Lead Software Engineer |
| **Approver** | Chief Architect |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Database Engineers, Software Architects, Backend Developers, Data Engineers |
| **Dependencies** | [DOC-SATYA-SYS-001](./01_Software_Requirement_Specification_SRS.md) |

---

## 1. Domain High-Level Entities

```mermaid
erDiagram
    REF_VILLAGE ||--o{ GOVERNMENT_AGENCY : locates
    REF_VILLAGE ||--o{ VILLAGE_ASSET : owns
    REF_VILLAGE ||--o{ POSYANDU_RECORD : tracks
    EVENT ||--o{ TICKET_TIER : defines
    EVENT ||--o{ VENUE_ZONE : contains
    TICKET_TIER ||--o{ TICKET : issues
    ATTENDEE ||--o{ TICKET : owns
    TICKET ||--o{ CHECKIN_LOG : generates
```

---

## 2. Master & Regional Data Entities

### 2.1 VILLAGE_ASSET (Inventaris Barang Milik Desa / OPD)
| Attribute Name | Data Type | Nullable | Constraints & Rules | Encryption Level |
| :--- | :--- | :---: | :--- | :--- |
| `asset_id` | UUIDv4 | No | Primary Key | None |
| `village_code` | VARCHAR(10) | No | Foreign Key -> `ref_villages.village_code` | None |
| `asset_code` | VARCHAR(50) | No | Unique Code Permendagri 47/2016 | None |
| `asset_name` | VARCHAR(200) | No | Nama Resmi Barang/Aset | None |
| `category` | VARCHAR(50) | No | `['TANAH', 'BANGUNAN', 'PERALATAN', 'KENDARAAN']` | None |
| `asset_value` | NUMERIC(15,2)| No | Nilai Perolehan Aset (Rupiah) | None |
| `qr_code_tag` | VARCHAR(64) | No | Unique Asset QR Signature | None |

### 2.2 POSYANDU_RECORD (Pencatatan Kesehatan & Stunting Desa)
| Attribute Name | Data Type | Nullable | Constraints & Rules | Encryption Level |
| :--- | :--- | :---: | :--- | :--- |
| `record_id` | UUIDv4 | No | Primary Key | None |
| `village_code` | VARCHAR(10) | No | Foreign Key -> `ref_villages.village_code` | None |
| `child_name` | VARCHAR(150) | No | Nama Anak Balita | Encrypted AES-256 |
| `birth_date` | DATE | No | Tanggal Lahir | None |
| `weight_kg` | NUMERIC(5,2) | No | Berat Badan (kg) | None |
| `height_cm` | NUMERIC(5,2) | No | Tinggi/Panjang Badan (cm) | None |
| `stunting_status`| VARCHAR(30) | No | `['SANGAT_PENDEK', 'PENDEK', 'NORMAL', 'TINGGI']` | None |

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior Data Analyst | Baseline Data Requirements Specification |
| 1.1.0 | 2026-08-02 | Data Architecture Squad | Embedded Data Requirements for `VILLAGE_ASSET` & `POSYANDU_RECORD` |
