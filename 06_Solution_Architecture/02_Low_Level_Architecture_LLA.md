# Low-Level Architecture (LLA) Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-ARCH-002 |
| **Title** | Low-Level Architecture Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Solution Architecture Practice |
| **Author** | Senior Backend Architect |
| **Reviewer** | Lead Software Engineer, Principal Architect |
| **Approver** | Chief Architect |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Software Developers, DevOps Engineers, System Engineers |
| **Dependencies** | [DOC-SATYA-ARCH-001](./01_High_Level_Architecture_HLA.md) |

---

## 1. Clean Architecture Package Layout (Golang Scan Service)

Layanan `Scan Validation Engine` mengadopsi standar **Clean / Hexagonal Architecture**:

```
cmd/
  server/
    main.go                   # Application Entrypoint & Wire Injection
internal/
  domain/                     # Core Domain Entities & Interfaces (Pure Go)
    ticket.go
    checkin.go
    errors.go
  usecase/                    # Business Logic / Use Cases
    validate_scan_uc.go
    sync_offline_logs_uc.go
  infrastructure/             # Technical Implementations (Adapters)
    persistence/
      sqlite_repo.go
      postgres_repo.go
      redis_cache.go
    http/
      scan_handler.go
      middleware.go
```

---

## 2. Low-Level Verification Logic Sequence

```mermaid
sequenceDiagram
    autonumber
    participant Client as Mobile Scanner App
    participant Handler as ScanHTTPHandler
    participant UC as ValidateScanUseCase
    participant Cache as RedisCache
    participant DB as PostgreSQL DB
    participant Queue as KafkaProducer

    Client->>Handler: POST /api/v1/scan/verify (Payload: encrypted_qr)
    Handler->>UC: Execute(ctx, raw_payload)
    UC->>UC: Decrypt HMAC Signature using Secret Key
    
    alt QR Payload Malformed / Expired
        UC-->>Handler: Return ErrInvalidQRCode
        Handler-->>Client: 400 Bad Request (Invalid QR)
    end

    UC->>Cache: GetTicketState(ticket_id)
    
    alt Cache Hit (Ticket Exists in Redis)
        Cache-->>UC: Return TicketCacheRecord
    else Cache Miss
        UC->>DB: Query Ticket Record by Code
        DB-->>UC: Return TicketDBRecord
        UC->>Cache: SetTicketState(ticket_id, record, 24h)
    end

    alt Ticket Status == CHECKED_IN
        UC-->>Handler: Return ErrAlreadyCheckedIn (Timestamp)
        Handler-->>Client: 409 Conflict (Duplicate Ticket)
    else Ticket Status == APPROVED
        UC->>Cache: UpdateTicketStatus(ticket_id, "CHECKED_IN")
        UC->>Queue: PublishEvent("ticket.checked_in", payload)
        UC-->>Handler: Return ScanSuccessResult
        Handler-->>Client: 200 OK (Access Granted)
    end
```

---

## 3. Memory & Concurrency Pooling

* **Worker Pool**: 50 Goroutines dikonfigurasi untuk menangani permintaan dekompresi dan dekripsi HMAC secara independen tanpa *lock contention*.
* **Database Connection Pool**: `MaxOpenConns = 100`, `MaxIdleConns = 25`, `ConnMaxLifetime = 5 Minutes`.

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior Backend Architect | Baseline Low-Level Architecture Specification |
