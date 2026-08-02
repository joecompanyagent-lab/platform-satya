# Test Scenarios & Test Cases Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-QA-002 |
| **Title** | Test Scenarios and Test Cases Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Quality Assurance Squad |
| **Author** | Senior QA Engineer |
| **Reviewer** | Lead QA, System Analyst |
| **Approver** | Head of Product |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | QA Testers, Software Developers, Scrum Masters |
| **Dependencies** | [DOC-SATYA-SYS-003](./../04_System_Analysis/03_User_Stories_and_Acceptance_Criteria.md) |

---

## 1. Test Suite: Mobile Gate Scan Verification

### Test Case: TC-SCAN-001 (Valid Offline Scan Verification)
* **Test Scenario**: Memverifikasi bahwa aplikasi Mobile Scanner dapat memvalidasi QR tiket yang sah saat perangkat dalam kondisi offline tanpa koneksi internet.
* **Pre-conditions**:
  1. Event DB lokal di mobile scanner sudah terisi 1.000 data tiket terenkripsi.
  2. Mode Pesawat (Flight Mode) di HP Scanner diaktifkan.

| Step # | Action | Expected System Response | Status |
| :--- | :--- | :--- | :---: |
| 1 | Buka Mobile Scanner App & pilih Gate 01. | Aplikasi menampilkan kamera viewfinder aktif + indikator "OFFLINE MODE". | PASS |
| 2 | Pindai QR Code Tiket Valid (e.g. `TK-VIP-001928`). | Sistem memproses QR via SQLite lokal dalam waktu < 200ms. | PASS |
| 3 | Amati tampilan layar dan audio. | Layar penuh berwarna HIJAU ("VALID VIP") + Suara Beep Sukses. | PASS |
| 4 | Matikan Mode Pesawat (Hubungkan Internet). | Background Service Worker mengunggah 1 log scan ke server cloud. | PASS |

---

### Test Case: TC-SCAN-002 (Duplicate Scan Prevention / Anti-Passback)
* **Test Scenario**: Memverifikasi bahwa pemindaian kedua pada tiket yang sama akan ditolak secara visual dan audio.

| Step # | Action | Expected System Response | Status |
| :--- | :--- | :--- | :---: |
| 1 | Pindai QR Tiket yang baru saja di-scan pada TC-SCAN-001. | Sistem mendeteksi status tiket di SQLite lokal = `CHECKED_IN`. | PASS |
| 2 | Amati respon visual dan audio. | Layar penuh berwarna MERAH ("ALREADY USED") + Audio Alarm + Timestamp Scan 1. | PASS |

---

## 2. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior QA Engineer | Baseline Test Scenarios & Test Cases |
