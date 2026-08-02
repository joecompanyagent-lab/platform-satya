# Master Data Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-DB-004 |
| **Title** | Master Data Specification |
| **Version** | 1.1.0 |
| **Status** | Approved |
| **Owner** | Master Data Management (MDM) Squad |
| **Author** | Data Architect |
| **Reviewer** | Database Architect, Software Engineers |
| **Approver** | Chief Architect |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Software Developers, Database Administrators, System Administrators |
| **Dependencies** | [DOC-SATYA-DB-003](./03_Data_Dictionary.md) |

---

## 1. Regional Government Administrative Master Data (Permendagri 58/2021)

Master Data Kode Wilayah Administrasi Pemerintahan (Kemendagri) menjadi **Master Reference** utama untuk sinkronisasi data antar instansi (SPBE & Satu Data Indonesia):

### 1.1 Master Data Sample: `ref_provinces` (Provinsi)
```sql
INSERT INTO ref_provinces (province_code, province_name, capital_city) VALUES
('31', 'DKI JAKARTA', 'JAKARTA PUSAT'),
('32', 'JAWA BARAT', 'BANDUNG'),
('33', 'JAWA TENGAH', 'SEMARANG'),
('34', 'DI YOGYAKARTA', 'YOGYAKARTA'),
('35', 'JAWA TIMUR', 'SURABAYA'),
('51', 'BALI', 'DENPASAR')
ON CONFLICT (province_code) DO NOTHING;
```

### 1.2 Master Data Sample: `ref_regencies` (Kabupaten / Kota)
```sql
INSERT INTO ref_regencies (regency_code, province_code, regency_name, administrative_type) VALUES
('32.04', '32', 'KABUPATEN BANDUNG', 'KABUPATEN'),
('32.73', '32', 'KOTA BANDUNG', 'KOTA'),
('31.71', '31', 'KOTA ADM. JAKARTA SELATAN', 'KOTA')
ON CONFLICT (regency_code) DO NOTHING;
```

---

## 2. System Reference Master Data (Seed Files)

### 2.1 Master Data: Agency Level Tiers (`ref_agency_levels`)
| Code | Display Name | Standard Reference |
| :--- | :--- | :--- |
| `PROVINSI` | Pemerintah Daerah Provinsi | SPBE / SIPD Kemendagri |
| `KABUPATEN` | Pemerintah Daerah Kabupaten/Kota | SPBE / SIPD Kemendagri |
| `KECAMATAN` | Kantor Kecamatan / Kapanewon | UU 23/2014 |
| `DESA` | Pemerintah Desa / Kelurahan | UU 6/2014 & SID |

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Data Architect | Baseline Master Data Specification |
| 1.1.0 | 2026-08-02 | Master Data Management Squad | Added Kemendagri Regional Administrative Master Data Seeds |
