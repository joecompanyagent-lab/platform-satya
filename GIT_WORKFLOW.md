# Panduan Praktis Git Branching Strategy & Workflow Developer Platform Satya

Panduan ini berisi standar dan tata cara pengelolaan source code, cabang (*branching*), penulisan pesan *commit*, Pull Request (PR), dan rilis aplikasi pada **Platform Satya**.

---

## 🌳 1. Hierarki & Struktur Branch Lingkungan (Environment Branches)

Untuk mendukung **Multi-Environment Delivery** yang tertib dan terisolasi dari QA hingga Production, Platform Satya menggunakan 4 branch lingkungan permanen (*long-lived*):

```mermaid
graph TD
    Prod["main (Production v1.0.0)"]
    Staging["staging (Pre-Production / UAT)"]
    Testing["testing (QA Testing / Automated Test)"]
    Dev["develop (Development Integration)"]
    
    Dev --> Testing
    Testing --> Staging
    Staging --> Prod
```

| Nama Branch | Lingkungan (Environment) | Peran & Deskripsi | Akses & Proteksi |
| :--- | :--- | :--- | :--- |
| **`main`** | **Production** | Source of Truth rilis live aplikasi. Berisi kode 100% stabil. | 🛑 **Strict Protected** (PR + 2 Approvals + CI Pass). |
| **`staging`** | **Staging / UAT** | Wadah pengujian integrasi akhir sebelum naik ke Production (User Acceptance Test). | 🛑 **Protected** (PR dari `testing` + CI Pass). |
| **`testing`** | **QA / Testing** | Tempat Tim QA menjalankan *Automated E2E Testing* & Load Testing (k6). | 🛑 **Protected** (PR dari `develop` + CI Pass). |
| **`develop`** | **Development** | Tempat penggabungan harian seluruh fitur baru dari para developer. | 🟢 Integration Branch (PR dari `feature/*`). |

---

## 🌿 2. Struktur Branch Fitur per Modul Platform Satya

Setiap pengembangan fitur baru dilakukan di branch temporer (*short-lived*) yang dinamai sesuai **Katalog Modul Platform Satya**:

| Kode Modul | Contoh Nama Branch Fitur | Deskripsi Fitur Modul |
| :--- | :--- | :--- |
| **CORE-EVENT** | `feature/SATYA-101-core-event-management` | Core Event, Tiket, & QR Code Check-in |
| **GOV-TENANT** | `feature/SATYA-102-multitenancy-governance` | Multi-Tenant Feature Flags & SaaS Subscription |
| **AI-COPILOT** | `feature/SATYA-103-ai-copilot-services` | Writer AI 5W+1H, Media AI, & SEO AI |
| **VILLAGE-ASSET** | `feature/SATYA-104-village-asset-management` | Modul Pengelolaan & Inventaris Aset Desa |
| **POSYANDU** | `feature/SATYA-105-posyandu-stunting-tracker` | Modul Pencatatan Posyandu & Pencegahan Stunting |
| **DISASTER** | `feature/SATYA-106-disaster-management-system` | Modul Tanggap Darurat & Kebencanaan Desa |
| **BROADCAST** | `feature/SATYA-107-citizen-broadcast-engine` | Engine Siaran Pesan & Pengumuman Warga |

---

## 🏷️ 3. Konvensi Penamaan Commit (Conventional Commits v1.0.0)

Format:
$$\texttt{\{type\}(\{scope\}): \{deskripsi-singkat-present-tense\}}}$$

Tipe Commit:
* `feat`: Fitur baru.
* `fix`: Perbaikan bug/defect.
* `docs`: Perubahan dokumentasi saja.
* `test`: Penambahan/perbaikan unit test.
* `refactor`: Perbaikan struktur kode tanpa merusak fungsi.
* `chore`: Pembaruan dependensi, build script, atau CI configuration.

Contoh Commit:
```git
feat(assets): add CRUD domain models for village asset inventory

- Create VillageAsset struct with Permendagri code reference
- Add unit test coverage for asset valuation
- Closes SATYA-104
```

---

## 🔀 4. Alur Integrasi & Release Pipeline

1. **Pengembangan Fitur**:
   - Dibuat dari `develop` $\rightarrow$ Branch `feature/SATYA-XXX-*`.
   - Di-merge ke `develop` via Pull Request (PR) setelah unit test lulus.
2. **Pengujian QA**:
   - `develop` di-PR ke branch `testing` untuk dieksekusi oleh Tim QA.
3. **UAT & Staging**:
   - Kode yang lulus QA di-PR dari `testing` ke `staging` untuk pengujian pemangku kepentingan (*stakeholders*).
4. **Rilis Production**:
   - Kode di-PR dari `staging` ke `main`, di-tag versi Semantic (`vX.Y.Z`), dan di-deploy otomatis.
