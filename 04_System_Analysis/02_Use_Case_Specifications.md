# Use Case Specifications

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-SYS-002 |
| **Title** | Use Case Specifications |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | System Analysis Squad |
| **Author** | Senior System Analyst |
| **Reviewer** | Solution Architect, Lead QA |
| **Approver** | Head of Software Engineering |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Software Developers, QA Engineers, System Analysts |
| **Dependencies** | [DOC-SATYA-SYS-001](./01_Software_Requirement_Specification_SRS.md) |

---

## 1. Use Case Diagram

```mermaid
usecaseDiagram
    actor Admin as "Event Administrator"
    actor Officer as "Field Officer"
    actor Attendee as "Event Attendee"
    
    package "Platform Satya System" {
        usecase UC01 as "UC-01: Create & Publish Event"
        usecase UC02 as "UC-02: Self-Register & Get Ticket"
        usecase UC03 as "UC-03: Validate Ticket Scan (Offline/Online)"
        usecase UC04 as "UC-04: Monitor Live Occupancy & Command"
        usecase UC05 as "UC-05: Submit & Approve Disbursement"
    }

    Admin --> UC01
    Admin --> UC04
    Admin --> UC05
    Attendee --> UC02
    Officer --> UC03
```

---

## 2. Detailed Use Case Specification: UC-03 (Validate Ticket Scan)

* **Use Case ID**: UC-SYS-03
* **Use Case Name**: Pemindaian & Verifikasi Tiket Peserta di Pintu Masuk
* **Primary Actor**: Field Officer (Petugas Lapangan)
* **Pre-conditions**: Petugas telah login ke Mobile Scanner App & data enkripsi tiket lokal sudah tersinkronisasi.
* **Post-conditions**: Status tiket berubah menjadi `CHECKED_IN`, log pemindaian tercatat lokal & ter-sync ke cloud, sinyal badge print terkirim.

### Main Success Scenario (Basic Flow):
1. Petugas mengarahkan kamera Mobile App ke QR Code peserta.
2. Mobile App mendekripsi payload QR menggunakan kunci simetris lokal.
3. Mobile App memeriksa record hash tiket di database SQLite lokal.
4. Sistem memverifikasi tiket **VALID** dan belum pernah di-scan (`status == APPROVED`).
5. Mobile App memperbarui status tiket lokal menjadi `CHECKED_IN` beserta timestamp.
6. Mobile App menampilkan UI Layar Hijau "ACCESS GRANTED" + suara *beep* sukses.
7. Mobile App mengirim sinyal via Bluetooth ke Thermal Printer untuk cetak ID Badge.
8. Service worker mengunggah log presensi ke server cloud di background.

### Alternative / Exception Flows:
* **A1. Tiket Sudah Digunakan (Anti-Passback)**:
  - Pada langkah 4, status tiket lokal sudah `CHECKED_IN`.
  - Sistem menampilkan Layar Merah "ALREADY USED" + audio alarm + timestamp scan pertama.
  - Petugas mengarahkan peserta ke Meja Problem Solving.
* **A2. QR Invalid / Unrecognized**:
  - Pada langkah 2, dekripsi QR gagal atau signature mismatch.
  - Sistem menampilkan Layar Merah "INVALID TICKET CODE".

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior System Analyst | Initial Detailed Use Cases Baseline |
