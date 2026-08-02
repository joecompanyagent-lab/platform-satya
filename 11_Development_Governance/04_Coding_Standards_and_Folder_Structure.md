# Coding Standards & Folder Structure Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-DEV-004 |
| **Title** | Coding Standards and Folder Structure Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Engineering Governance Board |
| **Author** | Principal Software Engineer |
| **Reviewer** | Tech Leads, Backend/Frontend Leads |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Software Developers, Code Reviewers, Technical Writers |
| **Dependencies** | [DOC-SATYA-ARCH-002](./../06_Solution_Architecture/02_Low_Level_Architecture_LLA.md) |

---

## 1. Folder Structure Standards (Go Backend Services)

Setiap microservice Golang wajib mengikuti struktur folder baku:

```
/
├── cmd/
│   └── app/
│       └── main.go           # Entrypoint aplikasi
├── internal/
│   ├── config/               # Load environment variables
│   ├── domain/               # Core entities & repository interfaces
│   ├── usecase/              # Application business logic
│   └── delivery/
│       ├── http/             # REST Handlers & Routing
│       └── ws/               # WebSocket Controllers
├── pkg/                      # Shared helper packages (Crypto, Logger)
├── db/
│   └── migrations/           # SQL Migration files (.sql)
├── Dockerfile                # Multi-stage production OCI build
├── Makefile                  # Local developer tasks
└── go.mod
```

---

## 2. Coding Guidelines & Linting Rules

### 2.1 Backend (Go & Node.js)
* **Error Handling**: Dilarang mengabaikan error (`_ = err`). Seluruh error wajib di-wrap dengan konteks (`fmt.Errorf("failed to scan ticket: %w", err)`).
* **Linter Tooling**: `golangci-lint` (wajib pass tanpa warning sebelum commit).

### 2.2 Frontend (TypeScript & Next.js)
* **Strict Type Safety**: Properti `any` dilarang keras (*TypeScript Strict Mode = true*).
* **Linter Tooling**: ESLint dengan config `eslint-config-next` dan Prettier code formatter.

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Principal Software Engineer | Baseline Coding Standards & Folder Structure |
