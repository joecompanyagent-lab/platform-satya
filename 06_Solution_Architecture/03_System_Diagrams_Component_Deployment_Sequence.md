# System Diagrams: Component, Deployment, & Sequence Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-ARCH-003 |
| **Title** | System Diagrams Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Solution Architecture Practice |
| **Author** | Lead Architect |
| **Reviewer** | Technical Program Manager, DevOps Lead |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Software Engineers, Solution Architects, QA Engineers, System Integrators |
| **Dependencies** | [DOC-SATYA-ARCH-001](./01_High_Level_Architecture_HLA.md) |

---

## 1. Component Diagram

Visualisasi hubungan antar komponen modul perangkat lunak internal Platform Satya:

```mermaid
componentDiagram
    package "Satya Web & Mobile Clients" {
        [Admin Dashboard UI]
        [Mobile Scan PWA Engine]
    }

    package "API Gateway & Security Perimeter" {
        [Kong Gateway]
        [OAuth2 Auth Guard]
    }

    package "Backend Services Core" {
        [Scan Controller] --> [QR Validation Logic]
        [QR Validation Logic] --> [Offline Sync Worker]
        [Event Controller] --> [Ticket Quota Manager]
        [Command Controller] --> [WebSocket Broadcaster]
    }

    package "Persistence & Caching" {
        database "PostgreSQL Main"
        database "Redis Cache"
        database "SQLite Local (Mobile)"
    }

    [Admin Dashboard UI] --> [Kong Gateway]
    [Mobile Scan PWA Engine] --> [SQLite Local (Mobile)]
    [Mobile Scan PWA Engine] --> [Kong Gateway]
    [Kong Gateway] --> [OAuth2 Auth Guard]
    [OAuth2 Auth Guard] --> [Scan Controller]
    [OAuth2 Auth Guard] --> [Event Controller]
    [OAuth2 Auth Guard] --> [Command Controller]

    [QR Validation Logic] --> [Redis Cache]
    [Ticket Quota Manager] --> [PostgreSQL Main]
    [WebSocket Broadcaster] --> [Redis Cache]
```

---

## 2. Deployment Topology Diagram (Kubernetes Environment)

```mermaid
graph TB
    subgraph Public Internet
        Client[End Users & Field Officers]
    end

    subgraph Edge Security Tier
        WAF[Cloudflare WAF / Anti-DDoS]
    end

    subgraph Kubernetes Cluster (Production K8s)
        Ingress[Ingress NGINX Controller]

        subgraph Namespace: satya-core
            AuthPod[Pod: Auth Microservice (x3)]
            ScanPod[Pod: Scan Microservice (x10)]
            CommandPod[Pod: WebSocket Service (x4)]
            EventPod[Pod: Event Microservice (x3)]
        end

        subgraph Namespace: satya-data
            RedisPod[StatefulSet: Redis Sentinel Cluster (x3)]
        end
    end

    subgraph Managed Cloud Services Tier
        ManagedPostgres[(AWS RDS PostgreSQL Multi-AZ)]
        ManagedKafka[(AWS MSK Kafka Cluster)]
    end

    Client --> WAF
    WAF --> Ingress
    Ingress --> AuthPod
    Ingress --> ScanPod
    Ingress --> CommandPod
    Ingress --> EventPod

    ScanPod --> RedisPod
    ScanPod --> ManagedKafka
    EventPod --> ManagedPostgres
```

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Lead Architect | Baseline System Diagrams Specification |
