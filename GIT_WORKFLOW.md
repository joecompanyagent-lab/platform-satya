# Panduan Praktis Git Branching Strategy & Workflow Developer Platform Satya

Panduan ini berisi standar dan katalog **22 Branch Proyek Resmi** yang telah diinisialisasi dan diatur dalam repositori **Platform Satya**.

---

## 🌳 1. Hierarki & Daftar 22 Branch Resmi Proyek

Repositori Platform Satya dikelola dengan 22 branch terstruktur yang mencakup 4 Environment Branches, 10 Feature Module Branches, 2 Bugfix Branches, 2 Chore Branches, 2 Release Branches, 1 Hotfix Branch, dan 1 Documentation Branch:

```mermaid
graph TD
    Main["main (Production)"]
    Staging["staging (Pre-Prod / UAT)"]
    Testing["testing (QA Automation)"]
    Develop["develop (Dev Integration)"]

    Develop --> Testing
    Testing --> Staging
    Staging --> Main
```

---

### A. Environment Branches (4 Branch Permanen)
1. **`main`**: Production Environment (Kode 100% stabil siap rilis live).
2. **`staging`**: Pre-Production / UAT Environment (Tempat pengujian bersama stakeholder).
3. **`testing`**: QA Testing Environment (Tempat eksekusi tes otomatisasi & load testing k6).
4. **`develop`**: Development Integration Environment (Tempat integrasi kode harian tim).

---

### B. Feature Module Branches (10 Branch Fitur Utama)
5. **`feat/SATYA-01-core-event-management`**: Core Event Engine, Tiket, & QR Check-in HMAC.
6. **`feat/SATYA-02-multitenancy-governance`**: Multi-Tenant Feature Flags & Subscriptions.
7. **`feat/SATYA-03-ai-copilot-services`**: Writer AI 5W+1H, Media AI, & SEO AI Engine.
8. **`feat/SATYA-04-village-asset-management`**: Modul Pengelolaan Inventaris & Aset Desa.
9. **`feat/SATYA-05-posyandu-stunting-tracker`**: Modul Kesehatan Ibu/Anak & Tracker Stunting.
10. **`feat/SATYA-06-disaster-management-system`**: Modul Tanggap Darurat & Kebencanaan Desa.
11. **`feat/SATYA-07-citizen-broadcast-engine`**: Engine Siaran Pengumuman & Broadcast Warga.
12. **`feat/SATYA-08-spbe-sipd-governance`**: Tata Kelola SPBE, SIPD, & JSONB EAV Metamodel.
13. **`feat/SATYA-09-admin-dashboard-ui`**: Dashboard Web Admin Console & Gate Operator Portal.
14. **`feat/SATYA-10-citizen-mobile-portal`**: Portal Warga & Application Scanner Mobile.

---

### C. Maintenance, Security & Release Branches (8 Branch Pendukung)
15. **`bugfix/SATYA-BUG-01-offline-sync-queue`**: Perbaikan antrean sinkronisasi scan offline.
16. **`bugfix/SATYA-BUG-02-hmac-qr-verification`**: Perbaikan enkripsi QR Code.
17. **`hotfix/SATYA-HOTFIX-v1.0.1`**: Perbaikan darurat (*emergency patch*) Production.
18. **`release/v1.0.0`**: Release Baseline v1.0.0.
19. **`release/v1.1.0`**: Release Candidate v1.1.0.
20. **`chore/SATYA-DEVOPS-ci-cd-pipelines`**: Infrastruktur CI/CD GitHub Actions & Monitoring.
21. **`chore/SATYA-SEC-owasp-audit`**: Audit Keamanan OWASP Top 10 & Enkripsi PII AES-256.
22. **`docs/SATYA-SDLC-master-documentation`**: Dokumentasi SDLC 17 Fase Master Index.

---

## 🏷️ 2. Konvensi Commit Message (Conventional Commits v1.0.0)

Format:
$$\texttt{\{type\}(\{scope\}): \{deskripsi-singkat-present-tense\}}}$$

Contoh:
```git
feat(posyandu): implement stunting growth chart validation logic

- Add height & weight percentile calculation
- Add unit tests for stunting threshold
- Closes SATYA-05
```

---

## 🔀 3. Aturan PR & Strategy Merge
- **Merge Strategy**: **Squash and Merge**. Seluruh commit pada branch fitur di-squash menjadi 1 commit bersih pada branch `develop`.
