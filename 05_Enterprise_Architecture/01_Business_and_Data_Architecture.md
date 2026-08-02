# Business & Data Architecture Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-EA-001 |
| **Title** | Business and Data Architecture Specification |
| **Version** | 1.1.0 |
| **Status** | Approved |
| **Owner** | Enterprise Architecture Board |
| **Author** | Principal Enterprise Architect |
| **Reviewer** | Solution Architect, Lead Data Architect |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Enterprise Architects, Solution Architects, Data Architects |
| **Dependencies** | [DOC-SATYA-BUS-001](./../02_Business_Analysis/01_Business_Requirement_Document_BRD.md) |

---

## 1. Business Architecture Blueprint

Arsitektur Bisnis Platform Satya mencakup **4-Tier Regional Governance Information Architecture** (Provinsi, Kabupaten/Kota, Kecamatan, dan Desa/Kelurahan):

```mermaid
graph TD
    subgraph Governance Domain Architecture
        PROV[Provinsi: Samsat Pajak PKB, PPDB High School, Emergency BPBD Prov]
        KAB[Kab/Kota: Perizinan DPMPTSP, Dukcapil KTP, Bed RSUD, UMK Disnaker]
        KEC[Kecamatan: Pelayanan PATEN, Musrenbang Kecamatan, Trantibum]
        DESA[Desa: Surat Keterangan SKU/SKTM, Bansos BLT, Posyandu Stunting]
    end

    PROV --> KAB
    KAB --> KEC
    KEC --> DESA
```

---

## 2. Core Business Domains & Capabilities

1. **Provincial Level Domain**: Samsat Pajak Kendaraan (PKB), PPDB SMA/SMK, Jalan Provinsi, Mitigasi BPBD Provinsi, Investor Portal.
2. **Regency / City Level Domain**: Perizinan DPMPTSP (OSS RBA), Disdukcapil KTP/Akta, Bed RSUD & Stunting Kab, UMK Disnaker, Transportasi Kota.
3. **District Level Domain**: Pelayanan PATEN Kecamatan, Musrenbang Kecamatan, Komando Trantibum Satpol PP.
4. **Village Level Domain**: Surat Keterangan Desa (SKU/SKTM), Bansos BLT, Posyandu Stunting Tracker, Transparansi APBDesa.
5. **Event & Operation Command Domain**: Multi-tier Event Engine, High-speed Offline Scanner, Dynamic HMAC QR, Real-time Command Hub.

---

## 3. Data Architecture Model (Kemendagri Multi-Tenant Scope Engine)

Setiap transaksi data terikat pada hirarki Kode Wilayah Kemendagri:
`province_code (2-digit)` ➔ `regency_code (4-digit)` ➔ `district_code (6-digit)` ➔ `village_code (10-digit)`

Fitur **Dynamic Multi-Tenant Scope Engine** memastikan pengguna (Warga/ASN) secara otomatis melihat Dashboard & Informasi sesuai hirarki wilayahnya secara aman dan terisolasi.

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Principal Enterprise Architect | Baseline Business & Data Architecture |
| 1.1.0 | 2026-08-02 | Enterprise Architecture Board | Integrated 4-Tier Regional Governance Information Architecture (Provinsi, Kab/Kota, Kecamatan, Desa) |
