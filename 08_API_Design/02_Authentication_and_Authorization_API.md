# Authentication & Authorization API Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-API-002 |
| **Title** | Authentication and Authorization API Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Security & API Guild |
| **Author** | Senior Security Engineer |
| **Reviewer** | Backend Lead, Solution Architect |
| **Approver** | Chief Architect |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Backend Developers, Mobile Engineers, Frontend Developers, Security QA |
| **Dependencies** | [DOC-SATYA-API-001](./01_API_Specification_Rest_and_Websocket.md) |

---

## 1. Authentication Flow (OAuth 2.0 + OpenID Connect)

Seluruh permintaan ke API Platform Satya (kecuali endpoint publik seperti portal registrasi) memerlukan otentikasi berbasis **JWT Bearer Token**:

```mermaid
sequenceDiagram
    autonumber
    actor Officer as Mobile Officer
    participant Client as Mobile App
    participant AuthAPI as Auth Microservice
    participant Gateway as Kong Gateway
    participant ScanAPI as Scan Service

    Officer->>Client: Input Username & PIN / Password
    Client->>AuthAPI: POST /api/v1/auth/login
    AuthAPI->>AuthAPI: Validate Credentials & Generate RSA256 Signed JWT
    AuthAPI-->>Client: 200 OK (Access Token 15m + Refresh Token 7d)
    
    Note over Client,ScanAPI: Subsequent Authorized API Calls
    Client->>Gateway: POST /api/v1/scan/verify (Header: Bearer <jwt>)
    Gateway->>Gateway: Validate RSA Public Key Signature & Expiry
    Gateway->>ScanAPI: Forward Request with X-User-ID & X-Roles Headers
    ScanAPI-->>Client: 200 OK (Protected Data Returned)
```

---

## 2. JWT Access Token Payload Structure

Algoritma Tanda Tangan: `RS256` (Asymmetric Public/Private Key Pair).

```json
{
  "iss": "https://auth.satya.event.id",
  "sub": "usr_998877665544332211",
  "aud": "https://api.satya.event.id",
  "exp": 1785581844,
  "nbf": 1785580944,
  "iat": 1785580944,
  "jti": "jwt_id_001122334455667788",
  "user_metadata": {
    "full_name": "Rahmat Wijaya",
    "email": "rahmat.officer@satya.event.id",
    "roles": ["FIELD_OFFICER", "SCANNER_OPERATOR"],
    "assigned_gate": "GATE-01-MAIN"
  }
}
```

---

## 3. Scope & Role-Based Access Control (RBAC) Enforcement

| API Endpoint | HTTP Method | Permitted Roles | Required OAuth Scope |
| :--- | :---: | :--- | :--- |
| `/v1/events` | POST | `EVENT_ADMIN`, `SYSTEM_ADMIN` | `events:write` |
| `/v1/scan/verify` | POST | `FIELD_OFFICER`, `EVENT_ADMIN` | `scan:execute` |
| `/v1/finance/approve` | POST | `FINANCE_MANAGER`, `CTO` | `finance:approve` |
| `/v1/command-hub/stream` | GET (WSS) | `COMMAND_DIRECTOR`, `EVENT_ADMIN` | `metrics:read` |

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior Security Engineer | Baseline Authentication & Authorization API Specification |
