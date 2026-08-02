# Business Processes & Workflows

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-BUS-002 |
| **Title** | Business Processes and Workflows Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Business Analysis Squad |
| **Author** | Senior Business Process Analyst |
| **Reviewer** | Operations Lead, Solution Architect |
| **Approver** | Head of Product |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Business Analysts, System Analysts, UI/UX Designers, Developers |
| **Dependencies** | [DOC-SATYA-BUS-001](./01_Business_Requirement_Document_BRD.md) |

---

## 1. End-to-End Core Business Process

Platform Satya mencakup alur bisnis utama dari perencanaan hingga pelaporan:

```mermaid
workflow
    title Business Process Lifecycle Platform Satya
    
    subgraph Phase 1: Pre-Event
        P1[Buat Event & Template] --> P2[Definisikan Tiket & Kuota]
        P2 --> P3[Persetujuan Anggaran Event]
        P3 --> P4[Publikasi Portal Pendaftaran]
    end

    subgraph Phase 2: Registration & Ticketing
        R1[Peserta Isu Formulir] --> R2[Verifikasi Data / Pembayaran]
        R2 --> R3[Generate QR Code Pass & E-Ticket]
    end

    subgraph Phase 3: On-Site Execution
        O1[Pemindaian QR di Gate] --> O2[Cetak Badge & Verifikasi]
        O2 --> O3[Monitoring Kepadatan Real-time]
        O3 --> O4[Penanganan Insiden Lapangan]
    end

    subgraph Phase 4: Post-Event Governance
        G1[Penutupan Presensi] --> G2[Rekapitulasi Keuangan & Audit Log]
        G2 --> G3[Penerbitan E-Sertifikat Otomatis]
    end

    Phase 1 --> Phase 2
    Phase 2 --> Phase 3
    Phase 3 --> Phase 4
```

---

## 2. Sub-Process Breakdown: Financial Disbursement Workflow

Proses pengeluaran anggaran dan klaim pengeluaran diatur dalam alur persetujuan terintegrasi:

```mermaid
stateDiagram-v2
    [*] --> DraftSubmitted: Pengajuan oleh Panitia
    DraftSubmitted --> ManagerReview: Validasi Dokumen Pendukung
    
    state ManagerReview {
        [*] --> CheckBudgetLimit
        CheckBudgetLimit --> ApprovedByManager: Budget Available
        CheckBudgetLimit --> Rejected: Exceeds Cap
    }

    ManagerReview --> FinanceApproval: Manager Approve
    FinanceApproval --> Disbursed: Finance Release Fund
    FinanceApproval --> Rejected: Budget Hold / Query
    
    Disbursed --> AuditCompleted: Automated Audit Trail Logged
    AuditCompleted --> [*]
    Rejected --> [*]
```

---

## 3. Business Process Exception Matrix

| Process Step | Potential Failure / Exception | Standard Resolution Path | System Automation Rule |
| :--- | :--- | :--- | :--- |
| Ticket Scan | Double scan / Duplikasi QR code | Peringatan Merah "Tiket Sudah Digunakan", Tampilkan waktu & gate scan pertama. | Trigger Security Alert jika > 3 kali coba. |
| Registration | Data peserta tidak valid / kuota habis | Masukkan ke Waiting List otomatis. | Auto-notification jika ada pembatalan slot. |
| Budget Request | Dokumen nota fisik terindikasi fiktif | Eskalasi ke Internal Auditor & Hold Disbursement. | Flag AI OCR Score < 80%. |

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior Business Process Analyst | Initial Detailed Workflow Specification |
