# Panduan Praktis Git Branching Strategy & Workflow Developer Platform Satya

Panduan ini berisi standar dan tata cara pengelolaan source code, cabang (*branching*), penulisan pesan *commit*, Pull Request (PR), dan rilis aplikasi pada **Platform Satya**.

---

## 🌳 1. Struktur Branch Utama

| Nama Branch | Peran & Deskripsi | Perlindungan (Protection Rules) |
| :--- | :--- | :--- |
| **`main`** | **Production & SSOT**. Berisi kode stabil rilis siap pakai. | 🛑 Direct Push Dilarang. Wajib via PR + 2 Peer Approvals + CI Pass. |
| **`develop`** | **Staging Integration**. Tempat integrasi fitur sebelum masuk rilis. | 🛑 Direct Push Dilarang. Wajib via PR + CI Pass. |
| **`feature/*`** | Pengembangan fitur baru (durasi hidup maks: **2 hari kerja**). | 🟢 Dibuat dari `develop`, di-merge kembali ke `develop` via PR. |
| **`bugfix/*`** | Perbaikan defect selama sprint berjalan. | 🟢 Dibuat dari `develop`, di-merge kembali ke `develop` via PR. |
| **`hotfix/*`** | Perbaikan darurat mendesak di lingkungan Production. | 🔴 Dibuat langsung dari `main`, di-merge ke `main` & `develop`. |

---

## 🏷️ 2. Konvensi Penamaan Branch & Commit

### A. Format Penamaan Branch
$$\texttt{\{prefix\}/\{jira-ticket-id\}-\{deskripsi-kreatif-kebab-case\}}}$$

Contoh:
- `feature/SATYA-101-posyandu-stunting-module`
- `bugfix/SATYA-204-fix-hmac-qr-verification`
- `hotfix/SATYA-911-patch-jwt-expiration-leak`

### B. Format Conventional Commits v1.0.0
$$\texttt{\{type\}(\{scope\}): \{deskripsi-singkat-present-tense\}}}$$

Prefix Type:
* `feat`: Fitur baru.
* `fix`: Perbaikan bug/defect.
* `docs`: Pembaruan dokumentasi.
* `test`: Penambahan/perbaikan unit test.
* `refactor`: Perbaikan struktur kode tanpa mengubah fungsionalitas.
* `chore`: Perubahan dependensi, build script, atau CI configuration.

Contoh Commit Message:
```git
feat(auth): implement jwt token generation and bcrypt hash validation

- Add AuthUseCase with 15-minute token expiration
- Add unit tests for invalid password scenario

Closes SATYA-105
```

---

## 🔀 3. Alur Pull Request (PR) & Strategy Merge

1. **Buat Feature Branch**:
   ```bash
   git checkout develop
   git pull origin develop
   git checkout -b feature/SATYA-101-posyandu-stunting-module
   ```
2. **Commit & Push**:
   ```bash
   git add .
   git commit -m "feat(posyandu): add stunting record schema validation"
   git push origin feature/SATYA-101-posyandu-stunting-module
   ```
3. **Buka Pull Request (PR)**:
   - Pilih *Target Branch*: `develop`.
   - Isi checklist pada [PULL_REQUEST_TEMPLATE.md](file:///Users/mymac/Documents/CTC%20Event%20Management/Sindes%20Syatya%20SDLC/SDLC/.github/PULL_REQUEST_TEMPLATE.md).
   - Pastikan CI Pipeline di GitHub Actions lulus (*Build & Test Pass*).
4. **Merge Strategy**:
   - Gunakan **Squash and Merge** untuk menggabungkan seluruh commit perjalanan branch menjadi 1 commit bersih pada branch target.

---

## 🚨 4. Alur Hotfix Darurat (Production Emergency)

```mermaid
graph TD
    ProdBug[Bug Kritis di Production] --> BranchHotfix[Checkout Hotfix dari main]
    BranchHotfix --> FixCode[Perbaiki & Test Kode]
    FixCode --> PRMain[PR & Merge ke main]
    PRMain --> TagRelease[Buat Tag Rilis Baru vX.Y.Z]
    TagRelease --> SyncDev[Merge Hotfix ke develop]
```

1. Checkout branch hotfix dari `main`:
   ```bash
   git checkout main
   git pull origin main
   git checkout -b hotfix/SATYA-911-patch-jwt-leak
   ```
2. Setelah diperbaiki dan diuji, buat PR ke `main` dan `develop`.
