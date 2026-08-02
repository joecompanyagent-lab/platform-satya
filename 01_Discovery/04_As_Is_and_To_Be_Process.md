# As-Is & To-Be Process Analysis

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-DISC-004 |
| **Title** | As-Is and To-Be Business Process Analysis Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Process Excellence & Business Analysis Squad |
| **Author** | Senior Business Analyst |
| **Reviewer** | Operations Manager, Lead Architect |
| **Approver** | Head of Product |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Business Analysts, System Analysts, UI/UX Designers, Product Managers |
| **Dependencies** | [DOC-SATYA-DISC-002](./02_Problem_Statement_and_Opportunity_Analysis.md) |

---

## 1. As-Is Process Workflow (Current State)

Proses operasional acara eksisting ditandai oleh intervensi manual berulang dan ketergantungan pada media komunikasi terpisah:

```mermaid
sequenceDiagram
    autonumber
    actor Peserta
    actor Admin
    actor Petugas
    actor Keuangan

    Peserta->>Admin: Pendaftaran via Form Manual / Spreadsheet
    Admin->>Admin: Verifikasi manual & cetak tiket fisik
    Admin-->>Peserta: Email tiket manual (1-2 hari kerja)
    Note over Peserta,Petugas: Hari-H Acara di Venue
    Peserta->>Petugas: Tunjukkan tiket cetak / email
    Petugas->>Petugas: Cari nama di kertas spreadsheet presensi
    Petugas-->>Peserta: Berikan ID Badge fisik
    Note over Petugas,Keuangan: Rekap Pasca Acara
    Petugas->>Admin: Kumpulkan berkas fisik & bukti fisik
    Admin->>Keuangan: Rekap Excel pengeluaran & presensi (3-5 hari)
```

### Bottlenecks dalam As-Is Process:
* Verifikasi pendaftaran membutuhkan waktu hingga **48 jam**.
* Pemindaian presensi di lokasi venue memakan waktu **45 detik per peserta**.
* Rekap pengeluaran keuangan dan laporan presensi mengalami *lag* hingga **5 hari**.

---

## 2. To-Be Process Workflow (Platform Satya Target)

Platform Satya mengotomatisasi seluruh alur kerja secara end-to-end melalui integrasi real-time:

```mermaid
sequenceDiagram
    autonumber
    actor Peserta
    participant Satya Core Engine
    participant Mobile Scanner
    actor Panitia

    Peserta->>Satya Core Engine: Registrasi Portal / Mobile App
    Satya Core Engine->>Satya Core Engine: Auto-validation & instant e-ticket QR generation
    Satya Core Engine-->>Peserta: Push Notification + WhatsApp QR Pass (< 3 detik)
    Note over Peserta,Mobile Scanner: Hari-H Acara di Venue
    Peserta->>Mobile Scanner: Scan QR Code di Mobile Scanner App
    Mobile Scanner->>Satya Core Engine: Fast Local/Cloud Sync Verification (< 200ms)
    Satya Core Engine-->>Mobile Scanner: Access Granted & Auto Badge Print Signal
    Note over Panitia,Satya Core Engine: Real-time Command & Audit
    Satya Core Engine->>Panitia: Streaming Dashboard Analytics (Occupancy, Budget, Incidents)
```

---

## 3. Comparison Matrix: As-Is vs To-Be

| Metric / Dimension | As-Is Process | To-Be Process (Satya) | Impact / Delta |
| :--- | :--- | :--- | :--- |
| **Ticket Issuance Time** | 24 - 48 Jam | Instant (< 3 Detik) | **99.9% Perbaikan** |
| **Venue Check-in Rate** | 80 peserta / jam / pintu | 450 peserta / jam / pintu | **5.6x Lebih Cepat** |
| **Data Reconciliation** | 3 - 5 Hari Kerja | Real-Time Live Sync | **Instant Availability** |
| **Human Error Risk** | Tinggi (Human manual entry) | Sangat Rendah (Automated DB Constraints) | **Zero Discrepancy** |

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior Business Analyst | Baseline As-Is vs To-Be Document |
