# Maintenance & Operational Checklists Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-SOP-002 |
| **Title** | Maintenance and Operational Checklists Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | SRE & Field Operations |
| **Author** | Senior System Operator |
| **Reviewer** | Lead SRE, Operations Lead |
| **Approver** | Head of Operations |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | System Administrators, SREs, Field Officers, Support Staff |
| **Dependencies** | [DOC-SATYA-SOP-001](./01_Standard_Operating_Procedures_SOP.md) |

---

## 1. Pre-Event Readiness Checklist (H-3 s/d H-1)

- [ ] **Infrastructure Capacity**: EC2 / EKS Node scaling limit dinaikkan sesuai perkiraan peak traffic.
- [ ] **Database Connection Pool**: Pool size RDS dinaikkan & Read Replica terverifikasi sehat.
- [ ] **Mobile Hardware Audit**: 100% Mobile Scanner devices terisi baterai 100% & terinstall versi App terbaru.
- [ ] **Printer Roll Stock**: Ketersediaan kertas thermal badge minimal 2x dari jumlah peserta terdaftar.
- [ ] **Dry-Run Simulation**: Simulasi pemindaian 500 QR tiket serentak berhasil tanpa error.

---

## 2. Post-Event Cleanup & Maintenance Checklist (H+1)

- [ ] **Background Sync Flush**: Verifikasi 0 log scan tersisa di SQLite local scanner.
- [ ] **Data Archival**: Pindahkan log presensi ke S3 Glacier Long-term Storage.
- [ ] **Infrastructure Scale-Down**: Kurangi K8s worker node ke baseline normal operational mode.
- [ ] **Certificate Delivery**: Pemicu otomatis pengiriman E-Sertifikat via Email / WhatsApp aktif.

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior System Operator | Baseline Operational Checklists |
