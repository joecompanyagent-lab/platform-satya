# Business Rules Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-BUS-003 |
| **Title** | Business Rules Specification |
| **Version** | 1.1.0 |
| **Status** | Approved |
| **Owner** | Business Analysis Squad |
| **Author** | Lead Business Analyst |
| **Reviewer** | System Analyst, Compliance Officer |
| **Approver** | Head of Product |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Business Analysts, System Analysts, Developers, QA Engineers |
| **Dependencies** | [DOC-SATYA-BUS-001](./01_Business_Requirement_Document_BRD.md) |

---

## 1. Governance & Categorization

Aturan bisnis (*Business Rules*) pada Platform Satya dikelompokkan ke dalam kategori:
* **BR-MOD**: Modularitas & Saklar Fitur ON/OFF Instansi
* **BR-REG**: Pendaftaran & Tiket
* **BR-ACC**: Hak Akses & Check-In Venue
* **BR-FIN**: Keuangan & Anggaran
* **BR-SEC**: Keamanan & Privasi Data

---

## 2. Comprehensive Business Rules Catalogue

| Rule ID | Rule Category | Business Rule Description | Enforcement Level | System Reaction / Action |
| :--- | :--- | :--- | :--- | :--- |
| **BR-MOD-001** | Modular Engine | Seluruh modul opsional (Posyandu, Aset, AI Co-Pilot, Scanner) wajib dapat di-ON/OFF-kan per instansi via Feature Flag. | Mandatory (Hard) | Jika `is_enabled == FALSE`, API mengembalikan HTTP 403 & UI menyembunyikan menu terkait. |
| **BR-REG-001** | Registration | Satu NIK/Email hanya dapat didaftarkan untuk 1 tiket per jenis kategori acara. | Mandatory (Hard) | Reject pendaftaran kedua & tampilkan pesan error duplikasi. |
| **BR-REG-002** | Registration | Masa berlaku QR Code Tiket Dinamis diperbarui setiap 30 detik untuk mencegah screen recording. | Mandatory (Hard) | Invalidate QR lama jika pemindaian melebihi window 30s (Anti-Passback). |
| **BR-ACC-001** | Access Control | Peserta VIP mendapatkan akses bebas ke Main Stage & VIP Lounge; Peserta Reguler hanya ke Main Stage. | Mandatory (Hard) | Mobile scanner menolak scan (Suara alarm & layar merah) jika VIP Lounge di-scan tiket Reguler. |
| **BR-ACC-002** | Access Control | Batas maksimum kapasitas venue (Occupancy Cap) adalah 100% dari rekomendasi Keselamatan Fisik. | Critical (Hard) | Otomatis kunci pintu turnstile/gate jika kapasitas venue mencapai 98%. |
| **BR-FIN-001** | Finance | Pengajuan anggaran > Rp 50.000.000 wajib mendapatkan persetujuan bertingkat (Manager + VP Finance + CTO). | Mandatory (Hard) | Rutekan workflow ke 3 pintu approval sebelum tombol Disbursement aktif. |
| **BR-FIN-002** | Finance | Setiap pengajuan reimburse wajib melampirkan foto struk fisik asli yang diverifikasi AI OCR. | Mandatory (Hard) | Kunci pengajuan jika OCR confidence score < 85% atau tanggal struk di luar rentang acara. |

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Lead Business Analyst | Baseline Business Rules Specification |
| 1.1.0 | 2026-08-02 | Business Analysis Squad | Added BR-MOD-001 (Tenant Dynamic Feature Flag ON/OFF Activation Policy) |
