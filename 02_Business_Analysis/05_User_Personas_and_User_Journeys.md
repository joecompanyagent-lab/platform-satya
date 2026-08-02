# User Personas & User Journeys

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-BUS-005 |
| **Title** | User Personas and User Journeys Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | UI/UX & Product Design Squad |
| **Author** | Lead UX Researcher |
| **Reviewer** | Product Manager, Business Analyst |
| **Approver** | Head of UX & Product |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | UI/UX Designers, Frontend Developers, Mobile Engineers, QA Testers |
| **Dependencies** | [DOC-SATYA-BUS-001](./01_Business_Requirement_Document_BRD.md) |

---

## 1. Core User Personas

### Persona 1: Sarah (Event Director / Command Lead)
* **Demografi**: Usia 38 tahun, Pengalaman 12 tahun mengelola konferensi internasional.
* **Goals**: Mengontrol seluruh aspek acara dari satu dashboard, memastikan zero delay pada jadwal, dan merespon insiden secara presisi.
* **Pain Points**: Informasi lapangan terfragmentasi, sering terlambat mendapat laporan masalah teknis di gate entry.
* **Satya Value**: Real-time Command Center Dashboard dengan instant WebSocket alert.

### Persona 2: Budi (Field Scanning Officer / Volunteer)
* **Demografi**: Usia 22 tahun, Mahasiswa / Panitia Lapangan Temporary.
* **Goals**: Memroses antrean masuk secepat mungkin tanpa kebingungan sistem.
* **Pain Points**: Aplikasi scanner rumit, sering lag saat koneksi internet venue turun.
* **Satya Value**: Mobile Scanner App yang ringkas, responsif, dan bekerja 100% offline-first.

---

## 2. User Journey Map: Persona Budi (Field Scanning Officer)

```mermaid
journey
    title Journey Pemindaian Tiket Peserta di Venue Gate (Persona Budi)
    section Persiapan
      Buka Aplikasi Mobile Satya: 5: Budi
      Login & Pilih Gate 01: 4: Budi
      Sinkronisasi Data Tiket Offline: 5: Budi, Satya Engine
    section Pemindaian Peserta
      Minta Peserta Tunjukkan QR: 4: Budi
      Scan QR Tiket via Kamera HP: 5: Budi, Satya Engine
      Sistem Tampil Layar Hijau "VALID VIP": 5: Budi
      Cetak Automatic Badge & Izinkan Masuk: 5: Budi
    section Penanganan Kendala
      Scan Tiket Terduplikat (Layar Merah "USED"): 3: Budi
      Budi Tekan Tombol Escalation ke Security: 4: Budi, Satya Engine
```

---

## 3. Journey Touchpoints & UX Requirements

| Journey Phase | User Action | System Touchpoint | UX Requirement / Guideline |
| :--- | :--- | :--- | :--- |
| **Check-in Prep** | Buka Scanner App & Download Local DB. | Sync API Endpoint | Tampilkan progress bar sinkronisasi & indikator baterai + sinyal. |
| **Scanning** | Arahkan kamera ke QR tiket peserta. | Camera Stream + Decoders | Haptic feedback (getar singkat) + suara BEEP jernih saat scan sukses. |
| **Validation** | Lihat hasil verifikasi di layar. | Local SQLite Verification | Layar penuh warna kontras tinggi (Hijau = Valid, Merah = Invalid/Duplicate). |
| **Escalation** | Penanganan tiket bermasalah. | Flag Incident Button | Tombol eskalasi berukuran besar (minimal touch target 48x48dp). |

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Lead UX Researcher | Initial Personas & Journeys Document |
