# Installation Guide & FAQ Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-MAN-003 |
| **Title** | Installation Guide and FAQ Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Technical Documentation Squad |
| **Author** | Lead Technical Writer |
| **Reviewer** | Lead DevOps, Support Lead |
| **Approver** | Head of Product |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | System Engineers, DevOps Engineers, Support Staff |
| **Dependencies** | [DOC-SATYA-OPS-001](./../13_DevOps/01_CICD_Pipeline_Specification.md) |

---

## 1. Quick-Start Local Installation Guide (Docker Compose)

### System Prerequisites:
* Docker Engine 24.0+ & Docker Compose v2.20+
* Git 2.40+

```bash
# 1. Clone Repository Platform Satya
git clone https://github.com/satya-platform/satya-core.git
cd satya-core

# 2. Copy Environment Template
cp .env.example .env

# 3. Spin-up Infrastructure Stack (PostgreSQL, Redis, Kafka, Microservices)
docker compose up -d --build

# 4. Verify Stack Health
docker compose ps
curl http://localhost:8080/healthz
```

---

## 2. Frequently Asked Questions (FAQ)

* **Q: Apakah Mobile Scanner App dapat berjalan jika Wi-Fi venue terputus total?**
  - *A*: Ya. Mobile App menyinkronkan seluruh database tiket ke SQLite lokal secara otomatis sebelum acara dimulai. Pemindaian tetap berjalan offline 100%.

* **Q: Bagaimana cara menambah kuota tiket yang sudah habis?**
  - *A*: Admin dapat membuka portal Admin -> Pilih Event -> Pilih Ticket Tier -> Edit `Available Quota` -> Klik Save. Changes propagate live < 1 detik.

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Lead Technical Writer | Baseline Installation Guide & FAQ Specification |
