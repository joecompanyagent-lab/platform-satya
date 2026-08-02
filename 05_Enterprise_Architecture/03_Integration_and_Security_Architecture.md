# Integration & Security Architecture Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-EA-003 |
| **Title** | Integration and Security Architecture Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Enterprise Security & Integration Board |
| **Author** | Principal Security Architect |
| **Reviewer** | Chief Information Security Officer (CISO), Solution Architect |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Security Engineers, Integration Engineers, Software Engineers, DevOps |
| **Dependencies** | [DOC-SATYA-EA-002](./02_Application_and_Technology_Architecture.md) |

---

## 1. Enterprise Integration Architecture

Platform Satya mengadopsi prinsip **API-First Architecture** dengan 3 pola integrasi utama:

```mermaid
flowchart LR
    subgraph External Systems
        WhatsAppAPI[WhatsApp Gateway Provider]
        EmailGateway[SMTP / SendGrid Engine]
        PaymentGateway[National Payment Gateway]
    end

    subgraph Satya Integration Bus
        Kong[Kong API Gateway]
        MessageQueue[Kafka Async Event Bus]
    end

    subgraph Satya Core Microservices
        NotificationSvc[Notification Dispatch Service]
        PaymentSvc[Payment & Ledger Service]
    end

    NotificationSvc -->|Async Queue| MessageQueue
    MessageQueue --> WhatsAppAPI
    MessageQueue --> EmailGateway
    PaymentSvc -->|REST + Webhook| Kong
    Kong --> PaymentGateway
```

---

## 2. Zero-Trust Security Architecture Matrix

Platform Satya menerapkan prinsip **Zero Trust Architecture (ZTA)**: *"Never Trust, Always Verify"*.

```mermaid
graph TD
    User([User / Device Access Request]) --> WAF[Cloudflare WAF & DDoS Shield]
    WAF --> Kong[Kong Gateway mTLS Verification]
    Kong --> OIDC[OAuth2 / OIDC Token Inspector]
    OIDC -->|Valid JWT & Scopes| Microservice[Target Microservice]
    OIDC -->|Invalid Token / Scope| Deny[401/403 Forbidden Access Logged]
```

### Security Control Layers:
1. **Network Layer**: Private Subnet VPC isolation, Security Groups, mTLS untuk inter-service communication via Istio Service Mesh.
2. **Identity & Access Layer**: OAuth2 + OIDC dengan Short-Lived Access Tokens (15 menit) & Long-Lived Refresh Tokens (7 hari) tersimpan di HttpOnly Encrypted Cookie.
3. **Data Security Layer**: Enkripsi data at-rest menggunakan KMS AWS/Vault (AES-256) & in-transit TLS 1.3 mTLS.

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Principal Security Architect | Baseline Integration & Security Architecture |
