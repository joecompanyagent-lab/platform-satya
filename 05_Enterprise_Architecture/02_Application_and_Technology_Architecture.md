# Application & Technology Architecture Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-EA-002 |
| **Title** | Application and Technology Architecture Specification |
| **Version** | 1.1.0 |
| **Status** | Approved |
| **Owner** | Enterprise Architecture Board |
| **Author** | Principal Software Architect |
| **Reviewer** | Lead DevOps Engineer, Chief Architect |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Software Engineers, DevOps Engineers, Infrastructure Engineers |
| **Dependencies** | [DOC-SATYA-EA-001](./01_Business_and_Data_Architecture.md) |

---

## 1. Application Microservices Architecture Topology

Platform Satya dibangun menggunakan arsitektur **Modular Plug-and-Play Microservices Pattern** berbasis Event-Driven Architecture dengan **Dynamic Feature Flagging Engine**:

```mermaid
graph TD
    subgraph Client Applications Layer
        WebPortal[Web Command & Registration Portal]
        MobileApp[Mobile Scanner Officer App]
    end

    subgraph API Gateway & Feature Flag Perimeter
        KongGW[Kong Enterprise API Gateway]
        FeatureGuard[Tenant Feature Flag Guard Middleware]
        OAuthService[Keycloak OAuth2 / OpenID Connect Server]
    end

    subgraph Modular Microservices Layer (Dynamic ON/OFF Modules)
        AuthSvc[Auth & Role Service - ALWAYS ON]
        EventSvc[Event & Registration Service - Toggle ON/OFF]
        ScanSvc[High-Speed Scan Engine - Toggle ON/OFF]
        GovSvc[SPBE & Region Master Service - ALWAYS ON]
        AssetSvc[Village Asset Service - Toggle ON/OFF]
        PosyanduSvc[Stunting Posyandu Service - Toggle ON/OFF]
        AiSvc[AI Content & OCR Co-Pilot - Toggle ON/OFF]
    end

    subgraph Feature Configuration Store
        RedisFlag[(Redis Feature Flag Cache - Sub-millisecond Lookup)]
    end

    WebPortal --> KongGW
    MobileApp --> KongGW
    KongGW --> OAuthService
    KongGW --> FeatureGuard
    FeatureGuard -->|Check IsEnabled| RedisFlag
    FeatureGuard -->|Allowed| EventSvc
    FeatureGuard -->|Allowed| ScanSvc
    FeatureGuard -->|Allowed| AssetSvc
    FeatureGuard -->|Allowed| PosyanduSvc
    FeatureGuard -->|Allowed| AiSvc
```

---

## 2. Dynamic Feature Toggle Architecture Specification

Seluruh modul dan fitur Platform Satya bersifat **100% Modular** dan dapat Diaktifkan (**ON**) atau Dimatikan (**OFF**) secara dinamis per Instansi / Perangkat Daerah / Desa (`agency_id`) menyesuaikan dengan regulasi, anggaran, dan kebijakan pemerintahan setempat:

### 2.1 Feature Keys Registry (`ref_tenant_feature_flags`)
* `FEATURE_EVENT_TICKETING`: Modul pembuatan event & pendaftaran tiket.
* `FEATURE_OFFLINE_SCANNER`: Pemindaian offline gate mobile scanner.
* **`FEATURE_VILLAGE_ASSETS`**: Manajemen inventarisasi barang milik desa/OPD (Permendagri 47/2016).
* **`FEATURE_POSYANDU_STUNTING`**: Pencatatan tumbuh kembang balita & stunting desa (Permendagri 19/2011).
* **`FEATURE_AI_CONTENT_COPILOT`**: Penulisan berita AI, mencerahkan foto & optimasi SEO Google.
* **`FEATURE_AI_OCR_FINANCE`**: Verifikasi otomatis struk/nota pengeluaran keuangan via AI Vision.
* **`FEATURE_PUBLIC_COMPLAINT_AI`**: Disposisi otomatis pengaduan warga LAPOR!/PPID via NLP.

### 2.2 Execution Control Flow
1. **Backend Middleware**: Memeriksa `FeatureFlagService.IsEnabled(agency_id, feature_key)` via Redis Cache (<1ms lookup). Jika `OFF`, API mengembalikan `HTTP 404 Not Found / HTTP 403 Feature Disabled`.
2. **Frontend UI & Mobile App**: Mengambil daftar feature flag aktif milik instansi saat login. Menu navigasi, tombol aksi, dan kartu dashboard untuk fitur yang **OFF** otomatis disembunyikan (*Graceful UI Hiding*).

---

## 3. Enterprise Technology Stack Standard

| Layer | Technology Selected | Version | Selection Justification |
| :--- | :--- | :--- | :--- |
| **Frontend Web** | Next.js (React Framework) + TypeScript | 14.2+ | Server-Side Rendering (SSR) & Dynamic Modular Feature Hiding. |
| **Mobile App** | React Native / PWA Service Worker | 0.74+ | Code sharing cross-platform & Modular Feature Plugins. |
| **Backend Services** | Go (Golang) & Node.js (TypeScript) | Go 1.22+ / Node 20 LTS | Go untuk high-throughput scan & modular microservices engine. |
| **Feature Store Cache** | Redis Cluster | 7.2+ | Sub-millisecond lookup untuk evaluasi Feature Flag per request. |
| **API Gateway** | Kong API Gateway | 3.6+ | Plugin ecosystem & Tenant Feature Rate Limiting. |

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Principal Software Architect | Baseline Application & Technology Stack |
| 1.1.0 | 2026-08-02 | Enterprise Architecture Board | Integrated 100% Modular Plug-and-Play Architecture & Dynamic Feature Flag Engine |
