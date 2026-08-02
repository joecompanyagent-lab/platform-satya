# API Versioning & Governance Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-API-004 |
| **Title** | API Versioning and Governance Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | API Governance Board |
| **Author** | Principal API Architect |
| **Reviewer** | Lead DevOps, Software Engineering Leads |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | All Software Engineers, DevOps Engineers, API Consumers |
| **Dependencies** | [DOC-SATYA-API-001](./01_API_Specification_Rest_and_Websocket.md) |

---

## 1. API Versioning Strategy

Platform Satya menerapkan strategi **URI Path Versioning**:

$$\text{Format URL}: \texttt{https://api.satya.event.id/v\{MAJOR\_VERSION\}/\{RESOURCE\_NAME\}}$$

* **Major Version Bump (`v1` -> `v2`)**: Dipicu oleh *Breaking Changes* (e.g. Penghapusan field respon, perubahan tipe data wajib, restrukturisasi payload).
* **Minor & Patch Updates (`v1.1` -> `v1.2`)**: Penambahan field opsional baru atau bug fix internal yang **non-breaking**. Versi minor ditangani transparan pada URI `/v1`.

---

## 2. API Lifecycle & Deprecation Policy

```mermaid
stateDiagram-v2
    [*] --> Active: API Release (v1.0)
    Active --> Deprecated: New Major Version Released (v2.0)
    
    state Deprecated {
        [*] --> DeprecationHeaderAdded: Sunset Header 6-Month Window
        DeprecationHeaderAdded --> WarningLogged: Monitor Client Usage
    }

    Deprecated --> Retired: Sunset Window Expires (6 Months)
    Retired --> [*]: Endpoint Returns 410 Gone
```

### Deprecation Sunset Rules:
1. **Sunset Header Notice**: Menambahkan HTTP Header pada respon endpoint deprecated:
   - `Sunset`: `Wed, 02 Feb 2027 00:00:00 GMT`
   - `Link`: `<https://docs.satya.event.id/migration-v2>; rel="successor-version"`
2. **Grace Period**: Minimal **6 bulan** komunikasi resmi & asistensi migrasi sebelum API lama dimatikan total (*410 Gone*).

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Principal API Architect | Baseline API Versioning & Governance Specification |
