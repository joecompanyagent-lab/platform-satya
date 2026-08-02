# Validation Rules & Error Codes Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-API-003 |
| **Title** | Validation Rules and Error Codes Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | API Guild |
| **Author** | Senior Backend Engineer |
| **Reviewer** | Lead QA Engineer, Frontend Lead |
| **Approver** | Chief Architect |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Backend Engineers, Frontend Developers, Mobile Developers, QA Testers |
| **Dependencies** | [DOC-SATYA-API-001](./01_API_Specification_Rest_and_Websocket.md) |

---

## 1. Standard Error Envelope Response Format

Seluruh respon error dari API Platform Satya mengikuti format JSON standar RFC 7807 (Problem Details for HTTP APIs):

```json
{
  "code": "ERR_TICKET_ALREADY_USED",
  "message": "Tiket ini telah di-scan sebelumnya dan tidak dapat digunakan kembali.",
  "status_code": 409,
  "timestamp": "2026-08-02T10:18:00Z",
  "trace_id": "req-998877665544332211",
  "details": [
    {
      "field": "ticket_code",
      "issue": "Ticket first scanned at Gate 01 on 2026-08-02T09:30:00Z"
    }
  ]
}
```

---

## 2. Standardized Application Error Codes Table

| Error Code | HTTP Status | Category | User-facing Message (Bahasa Indonesia) | Resolution Action |
| :--- | :---: | :--- | :--- | :--- |
| `ERR_AUTH_INVALID_TOKEN` | 401 | Security | Sesi Anda telah berakhir, silakan login kembali. | Re-authenticate & Refresh Token. |
| `ERR_AUTH_FORBIDDEN` | 403 | Security | Anda tidak memiliki hak akses untuk tindakan ini. | Request Role Escalation via Admin. |
| `ERR_TICKET_NOT_FOUND` | 404 | Domain | Kode tiket tidak ditemukan dalam database acara. | Verify ticket QR code or re-issue. |
| `ERR_TICKET_ALREADY_USED` | 409 | Domain | Tiket ini telah di-scan sebelumnya (Terduplikasi). | Direct attendee to Helpdesk. |
| `ERR_VENUE_OVERCAPACITY` | 422 | Domain | Kapasitas venue telah penuh (Occupancy Cap Reached). | Hold entry until occupancy drops. |
| `ERR_RATE_LIMIT_EXCEEDED` | 429 | Network | Terlalu banyak permintaan API. Harap tunggu beberapa detik. | Exponential backoff retry. |
| `ERR_INTERNAL_SERVER` | 500 | System | Memproses terjadi kendala internal sistem. Harap coba lagi. | Trigger PagerDuty Alert to On-call SRE. |

---

## 3. Input Data Validation Rules

* **Email**: Required, RFC 5322 standard regex validation, lowercased.
* **Phone Number**: Required, E.164 standard regex format (`^\+[1-9]\d{1,14}$`).
* **Ticket Code**: Required, Exact 64-character hexadecimal HMAC string.

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior Backend Engineer | Baseline Validation Rules & Error Codes Specification |
