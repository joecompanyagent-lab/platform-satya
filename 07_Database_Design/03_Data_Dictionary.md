# Data Dictionary Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-DB-003 |
| **Title** | Data Dictionary Specification |
| **Version** | 1.4.0 |
| **Status** | Approved |
| **Owner** | Database Architecture Squad |
| **Author** | Senior Data Governance Specialist |
| **Reviewer** | Database Architect, Software Engineers |
| **Approver** | Head of Engineering |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Software Engineers, Data Analysts, QA Testers, System Analysts |
| **Dependencies** | [DOC-SATYA-DB-002](./02_Physical_Data_Model_and_ERD.md) |

---

## 1. Modular Feature Flag Engine Data Dictionary (`ref_tenant_feature_flags`)

---

## 2. Citizen Broadcasts & Public Requests Data Dictionary

### 2.1 Table: `citizen_broadcasts`
* **Description**: Menyimpan data siaran pengumuman darurat (serta-merta) & rutin pemerintah ke warga via WhatsApp/SMS/Notifikasi.

| Column Name | Data Type | Key Type | Nullable | Default Value | Description & Business Rules |
| :--- | :--- | :---: | :---: | :--- | :--- |
| `broadcast_id` | UUID | PK | No | `gen_random_uuid()` | Primary Key Siaran. |
| `village_code` | VARCHAR(10) | FK | No | None | Referensi ke `ref_villages.village_code`. |
| `broadcast_type`| VARCHAR(50) | None | No | None | Enum: `EMERGENCY_SERTA_MERTA`, `JADWAL_BERKALA`, `PENGUMUMAN_RUTIN`. |
| `title` | VARCHAR(200) | None | No | None | Judul Pengumuman Siaran. |
| `message_body` | TEXT | None | No | None | Isi Pesan Pengumuman. |
| `target_channel`| VARCHAR(20) | None | No | None | Enum: `WHATSAPP`, `SMS`, `PUSH_NOTIF`, `WEB_PORTAL`. |
| `status` | VARCHAR(20) | None | No | `'DRAFT'` | Enum: `DRAFT`, `SENDING`, `SENT`, `FAILED`. |

### 2.2 Table: `public_requests`
* **Description**: Data permohonan surat keterangan & informasi mandiri publik dari warga desa.

| Column Name | Data Type | Key Type | Nullable | Default Value | Description & Business Rules |
| :--- | :--- | :---: | :---: | :--- | :--- |
| `request_id` | UUID | PK | No | `gen_random_uuid()` | Primary Key Permohonan Warga. |
| `village_code` | VARCHAR(10) | FK | No | None | Referensi ke `ref_villages.village_code`. |
| `request_type` | VARCHAR(50) | None | No | None | Enum: `SURAT_KETERANGAN`, `INFORMASI_PPID`, `CEK_BANSOS`, `PENGADUAN`. |
| `citizen_name` | VARCHAR(150) | None | No | None | Nama Pemohon (Enkripsi PII AES-256). |
| `citizen_nik` | VARCHAR(16) | None | No | None | NIK Pemohon (Enkripsi PII AES-256). |
| `citizen_phone`| VARCHAR(20) | None | No | None | Nomor Telepon / WA Pemohon. |
| `status` | VARCHAR(30) | None | No | `'PENDING'` | Enum: `PENDING`, `PROCESSING`, `APPROVED`, `REJECTED`. |

---

## 3. Regional & Village Master Data Dictionary (Permendagri 58/2021 & SPBE)

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Data Governance Specialist | Baseline Data Dictionary Specification |
| 1.1.0 | 2026-08-02 | Database Architecture Squad | Embedded Data Dictionary for Regional & Village Government Entities |
| 1.2.0 | 2026-08-02 | Database Architecture Squad | Embedded Data Dictionary for `village_assets` & `posyandu_records` |
| 1.3.0 | 2026-08-02 | Database Architecture Squad | Embedded Data Dictionary for `ref_tenant_feature_flags` |
| 1.4.0 | 2026-08-02 | Database Architecture Squad | Embedded Data Dictionary for `citizen_broadcasts` & `public_requests` |
