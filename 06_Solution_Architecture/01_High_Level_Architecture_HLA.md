# High-Level Architecture (HLA) Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-ARCH-001 |
| **Title** | High-Level Architecture Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Solution Architecture Practice |
| **Author** | Lead Solution Architect |
| **Reviewer** | Chief Architect, Enterprise Architect |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Solution Architects, Lead Engineers, Tech Leads, Infrastructure Team |
| **Dependencies** | [DOC-SATYA-EA-002](./../05_Enterprise_Architecture/02_Application_and_Technology_Architecture.md) |

---

## 1. High-Level Architecture Overview

High-Level Architecture Platform Satya mendeskripsikan secara menyeluruh blok-blok bangunan solusi teknis yang terhubung secara resilient dan scalable:

```mermaid
graph TB
    subgraph Client Layer
        AdminWeb[Admin Web Console - Next.js]
        AttendeeWeb[Attendee Portal - React PWA]
        ScannerMobile[Officer Mobile Scanner - React Native / PWA]
    end

    subgraph Edge & Security Layer
        CDN[Cloudflare Enterprise WAF & CDN]
        Ingress[NGINX Kubernetes Ingress Controller]
    end

    subgraph Business Microservices Cluster
        AuthSvc[Auth & IAM Microservice]
        EventSvc[Event Management Microservice]
        ScanSvc[High-Speed Gate Scan Engine - Golang]
        CommandSvc[WebSocket Command Hub - Node.js]
        FinSvc[Finance Ledger Microservice]
    end

    subgraph Data & Persistence Layer
        DBPrimary[(PostgreSQL 16 Multi-AZ Primary)]
        DBRead[(PostgreSQL Read Replicas)]
        Redis[(Redis Cluster Cache & Session)]
        Kafka[(Apache Kafka Event Bus)]
    end

    AdminWeb --> CDN
    AttendeeWeb --> CDN
    ScannerMobile --> CDN
    CDN --> Ingress
    Ingress --> AuthSvc
    Ingress --> EventSvc
    Ingress --> ScanSvc
    Ingress --> CommandSvc
    Ingress --> FinSvc

    AuthSvc --> DBPrimary
    EventSvc --> DBPrimary
    ScanSvc --> Redis
    ScanSvc --> Kafka
    CommandSvc --> Redis
    FinSvc --> DBPrimary
    DBPrimary -->|Replication| DBRead
```

---

## 2. Key Architecture Principles

1. **Decoupled High-Speed Ingress**: Layanan pemindaian gerbang (*Scan Engine*) ditulis menggunakan **Golang** untuk menjamin latensi rendah (< 200ms) dan throughput tinggi tanpa membebankan microservice administrasi lainnya.
2. **Eventual Consistency & Offline Synchronization**: Aplikasi scanner lokal menyimpan data transaksi di SQLite lokal saat internet terputus dan melakukan *two-way sync* otomatis menggunakan Kafka event log saat jaringan kembali pulih.

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Lead Solution Architect | Baseline High-Level Architecture |
