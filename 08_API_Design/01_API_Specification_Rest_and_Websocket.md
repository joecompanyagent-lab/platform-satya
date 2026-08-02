# API Specification (REST & WebSocket)

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-API-001 |
| **Title** | API Specification REST and WebSocket |
| **Version** | 1.1.0 |
| **Status** | Approved |
| **Owner** | API Guild & Architecture Squad |
| **Author** | Lead API Architect |
| **Reviewer** | Frontend Lead, Mobile Lead, Backend Lead |
| **Approver** | Chief Architect |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Backend Developers, Frontend Developers, Mobile Engineers, QA Testers |
| **Dependencies** | [DOC-SATYA-ARCH-002](./../06_Solution_Architecture/02_Low_Level_Architecture_LLA.md) |

---

## 1. RESTful API Endpoint Catalog

Base URL: `https://api.satya.event.id/v1`

### 1.1 `POST /scan/verify` — Scan Ticket Verification Endpoint
* **Description**: Verifikasi QR code tiket peserta secara online/sync.
* **Headers**: `Authorization: Bearer <jwt>`, `X-Gate-ID: GATE-01-VIP`

#### Response Payload (200 OK — Access Granted):
```json
{
  "code": "SCAN_SUCCESS",
  "message": "Access Granted",
  "data": {
    "ticket_id": "c1f7a220-4e3f-4e00-9944-771122334455",
    "attendee_name": "Budi Santoso",
    "tier_name": "VIP Pass",
    "status": "CHECKED_IN",
    "checked_in_at": "2026-08-02T10:15:30Z"
  }
}
```

---

### 1.2 `POST /ai/generate-article` — AI Article & News Generator Endpoint
* **Description**: Menggenerasi artikel berita 400 kata 5W+1H dari poin-poin kunci atau saduran PDF.
* **Headers**: `Authorization: Bearer <jwt>`, `Content-Type: application/json`

#### Request Body Payload:
```json
{
  "bullet_points": [
    "Kerja bakti pembersihan saluran air Desa Sukamaju",
    "Dilaksanakan di Halaman Kantor Desa & RT 01-05",
    "Dihadiri Kepala Desa dan 120 warga masyarakat",
    "Penyerahan bantuan 50 bibit pohon mahoni"
  ],
  "tone": "POPULER_WARGA",
  "target_word_count": 450
}
```

#### Response Payload (200 OK):
```json
{
  "code": "AI_ARTICLE_SUCCESS",
  "message": "Artikel berita berhasil dibuat oleh AI",
  "data": {
    "title": "Warga Desa Sukamaju Antusias Ikuti Kerja Bakti dan Penanaman 50 Pohon Mahoni",
    "article_body": "<p><b>SUKAMAJU</b> — Semangat gotong royong warga Desa Sukamaju kembali terlihat jelas pada kegiatan kerja bakti pembersihan saluran air...</p>",
    "seo_meta_title": "Kerja Bakti Desa Sukamaju: Tanam 50 Pohon Mahoni",
    "seo_meta_description": "Warga Desa Sukamaju menggelar kerja bakti pembersihan saluran air dan penanaman 50 bibit pohon mahoni bersama Kepala Desa.",
    "url_slug": "kerja-bakti-desa-sukamaju-tanam-50-pohon-mahoni"
  }
}
```

---

### 1.3 `POST /ai/optimize-image` — AI Image Enhancer & WebP Compressor Endpoint
* **Description**: Mencerahkan foto gelap/backlight, smart crop 16:9, dan kompresi WebP dari 8MB ke < 150KB.
* **Headers**: `Authorization: Bearer <jwt>`, `Content-Type: multipart/form-data`

#### Response Payload (200 OK):
```json
{
  "code": "AI_IMAGE_SUCCESS",
  "message": "Gambar berhasil dioptimasi oleh AI",
  "data": {
    "original_size_bytes": 8388608,
    "optimized_size_bytes": 143360,
    "compression_ratio_pct": 98.2,
    "webp_image_url": "https://cdn.satya.event.id/media/2026/08/kerja-bakti-optimized.webp",
    "auto_alt_text": "Foto Kepala Desa Sukamaju menyerahkan bibit pohon mahoni kepada warga",
    "opengraph_banner_url": "https://cdn.satya.event.id/media/2026/08/og-kerja-bakti.jpg"
  }
}
```

---

## 2. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Lead API Architect | Baseline REST & WebSocket API Specification |
| 1.1.0 | 2026-08-02 | API Guild | Added `/ai/generate-article` and `/ai/optimize-image` REST API Specifications |
