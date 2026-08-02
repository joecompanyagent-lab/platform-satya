# RBAC, Session, & Password Policy Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-SEC-002 |
| **Title** | RBAC, Session, and Password Policy Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Enterprise Security Practice |
| **Author** | Senior Identity & Access Engineer |
| **Reviewer** | CISO, Lead Architect |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Software Engineers, System Administrators, Security Engineers |
| **Dependencies** | [DOC-SATYA-SEC-001](./01_Security_Requirements_and_Standards.md) |

---

## 1. Role-Based Access Control (RBAC) Permissions Matrix

| System Role | Event Config | Scan Gate | View Command Hub | Approve Budget | System Admin |
| :--- | :---: | :---: | :---: | :---: | :---: |
| **SYSTEM_ADMIN** | ✅ | ✅ | ✅ | ✅ | ✅ |
| **EVENT_ADMIN** | ✅ | ✅ | ✅ | ❌ | ❌ |
| **FIELD_OFFICER** | ❌ | ✅ | ❌ | ❌ | ❌ |
| **FINANCE_MANAGER**| ❌ | ❌ | ❌ | ✅ | ❌ |
| **COMMAND_DIRECTOR**| ❌ | ❌ | ✅ | ❌ | ❌ |

---

## 2. Password Policy Standards (NIST SP 800-63B Compliant)

1. **Minimum Length**: Minimal **12 karakter** (Panjang disarankan > 16 karakter).
2. **Complexity Rules**: Wajib mengandung kombinasi Huruf Besar (A-Z), Huruf Kecil (a-z), Angka (0-9), dan Simbol Spesial (`!@#$%^&*`).
3. **Breached Password Checking**: Sistem menolak password yang terdeteksi dalam database kebocoran publik (via HaveIBeenPwned API HIBP).
4. **Account Lockout**: Akun otomatis dikunci sementara (15 menit) setelah **5 kali berturut-turut** salah memasukkan password.

---

## 3. Session Management Policy

* **JWT Access Token Expiry**: **15 Menit** (Short-Lived).
* **Refresh Token Expiry**: **7 Hari** (Sliding Expiry).
* **Session Storage**: Access Token disimpan di memory state; Refresh Token disimpan di **HttpOnly, Secure, SameSite=Strict Cookie**.
* **Concurrent Session Limitation**: Maksimal 2 sesi aktif bersamaan per akun pengoperasian scanner.

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior Access Engineer | Baseline RBAC, Session & Password Policy |
