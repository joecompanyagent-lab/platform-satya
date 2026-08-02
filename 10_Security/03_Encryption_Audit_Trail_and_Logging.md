# Encryption, Audit Trail, & Logging Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-SEC-003 |
| **Title** | Encryption, Audit Trail, and Logging Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Security & Compliance Squad |
| **Author** | Senior Security Architect |
| **Reviewer** | Lead DevOps Engineer, Database Architect |
| **Approver** | CISO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Software Engineers, DevOps, Security Engineers, Auditors |
| **Dependencies** | [DOC-SATYA-SEC-001](./01_Security_Requirements_and_Standards.md) |

---

## 1. Cryptographic Encryption Standard

```mermaid
graph LR
    subgraph Data Transmission (In-Transit)
        TLS[TLS 1.3 Encryption / AES-128-GCM & ChaCha20-Poly1305]
    end

    subgraph Data Persistence (At-Rest)
        KMS[AWS KMS Managed Key Envelope Encryption]
        DBEncr[PostgreSQL Column Encr AES-256-GCM]
    end

    Client -->|TLS 1.3| Gateway
    Gateway -->|mTLS| Microservices
    Microservices -->|KMS Envelope| DBEncr
```

* **Data At-Rest**: Seluruh PostgreSQL EBS Volumes, S3 Buckets, dan Redis Snapshot dienkripsi penuh menggunakan **AES-256 GCM**.
* **Data In-Transit**: Ketersediaan wajib **TLS 1.3** dengan HTTP Strict Transport Security (HSTS) max-age 31536000 seconds.

---

## 2. Immutable Audit Trail Architecture

Setiap tindakan sensitif (Perubahan Anggaran, Perubahan Role User, Override Scan Tiket Manual) wajib dicatat dalam **Immutable Audit Log Table**:

| Audit Log Attribute | Description | Example Value |
| :--- | :--- | :--- |
| `audit_id` | UUID Primary Key | `aud_998877665544` |
| `actor_id` | User UUID | `usr_11223344` |
| `action_type` | Business Action | `FINANCE_DISBURSED` |
| `resource_id` | Target Entity UUID | `disb_00998877` |
| `before_state_hash` | SHA-256 of JSON before | `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` |
| `after_state_hash` | SHA-256 of JSON after | `f2ca1bb6c7e907d06dafe4687e579fce76b37e4e93b7605022da52e6ccc26fd2` |
| `hmac_signature` | Digital signature tamper-proof | `HMAC-SHA256(actor_id + action_type + timestamp, secret)` |

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior Security Architect | Baseline Encryption & Audit Trail Specification |
