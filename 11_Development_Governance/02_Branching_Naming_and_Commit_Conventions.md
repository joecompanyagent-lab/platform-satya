# Branch Naming & Commit Message Conventions Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-DEV-002 |
| **Title** | Branch Naming and Commit Conventions Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Engineering Governance Board |
| **Author** | Senior Engineering Manager |
| **Reviewer** | Tech Leads, DevOps Engineers |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | All Software Engineers, QA Engineers, DevOps Engineers |
| **Dependencies** | [DOC-SATYA-DEV-001](./01_Development_Workflow_and_Git_Strategy.md) |

---

## 1. Standard Branch Naming Convention

Format Penamaan Branch:
$$\texttt{\{type\}/\{jira-ticket-id\}-\{short-description-kebab-case\}}}$$

### Prefix Types:
* `feature/` : Pengembangan fitur baru (e.g. `feature/SATYA-102-offline-qr-validation`).
* `bugfix/`  : Perbaikan defect sprint berjalan (e.g. `bugfix/SATYA-204-scanner-bluetooth-reconnect`).
* `hotfix/`  : Perbaikan mendesak production (e.g. `hotfix/SATYA-911-fix-jwt-signature-leak`).
* `chore/`   : Update dependency, refactoring, atau CI pipeline (e.g. `chore/SATYA-050-upgrade-go-122`).

---

## 2. Conventional Commits Specification

Setiap commit message wajib mematuhi standar **Conventional Commits v1.0.0**:

Format:
$$\texttt{\{type\}(\{scope\}): \{short-description-in-present-tense\}}$$

```
feat(scan): implement local sqlite ticket verification logic

- Add DecryptHMACPayload helper function
- Add SQLite index for ticket_code lookup
- Unit test coverage added for offline validation

Closes SATYA-102
```

### Commit Types:
* `feat`: Fitur baru.
* `fix`: Perbaikan bug.
* `docs`: Perubahan dokumentasi saja.
* `style`: Formating kode, titik koma (tanpa mengubah logika).
* `refactor`: Refaktorisasi kode tanpa mengubah fungsionalitas.
* `test`: Penambahan atau perbaikan unit test.
* `chore`: Perubahan build script atau tool pendukung.

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior Engineering Manager | Baseline Branch & Commit Conventions |
