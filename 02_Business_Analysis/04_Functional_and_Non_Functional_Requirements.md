# Functional & Non-Functional Requirements Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-BUS-004 |
| **Title** | Functional and Non-Functional Requirements Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Business Analysis & System Engineering |
| **Author** | Lead Requirements Engineer |
| **Reviewer** | Chief Architect, Lead QA |
| **Approver** | CTO & Head of Product |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | System Analysts, Software Engineers, Solution Architects, Test Engineers |
| **Dependencies** | [DOC-SATYA-BUS-001](./01_Business_Requirement_Document_BRD.md) |

---

## 1. Functional Requirements (FR)

| Requirement ID | Module | Functional Description | Acceptance Standard | Priority |
| :--- | :--- | :--- | :--- | :--- |
| **FR-EVT-01** | Event Mgt | Sistem harus memungkinkan Admin membuat event baru dengan form parametrik (Nama, Tanggal, Venue, Kapasitas, Tier). | Event tersimpan di DB & URL portal pendaftaran ter-generate otomatis. | High |
| **FR-REG-01** | Registration | Sistem harus mengirimkan e-ticket berisikan Dynamic QR Code via Email dan WhatsApp API segera setelah registrasi terverifikasi. | E-ticket terkirim < 3 detik pasca submit. | High |
| **FR-ACC-01** | Mobile Scan | Aplikasi Mobile Scanner harus dapat membaca QR Code dan memverifikasi status tiket secara offline dalam waktu < 200ms. | Validasi sukses tanpa koneksi internet aktif. | High |
| **FR-CMD-01** | Command Center | Dashboard harus menampilkan peta panas (*heat map*) keterisian venue dan grafik lalu lintas gate secara live. | Grafis ter-update via WebSocket setiap 1 detik. | Medium |
| **FR-FIN-01** | Financial Ledger | Sistem harus mencatat log mutasi anggaran dengan tanda tangan digital (*digital signature*) untuk mencegah pengubahan data manual. | Data log bersifat immutable & tamper-proof. | High |

---

## 2. Non-Functional Requirements (NFR)

```mermaid
mindmap
  root((NFR Satya Platform))
    Performance & Scalability
      Latency P95 <= 200ms
      Throughput 5000 RPS Peak
      Auto-scaling 2s threshold
    Security & Compliance
      AES-256 at-rest encryption
      TLS 1.3 in-transit
      RBAC & Audit Trail 100%
      UU PDP Compliance
    Availability & DR
      99.99% Uptime SLA
      RPO <= 1 Minute
      RTO <= 15 Minutes
    Usability & Accessibility
      Mobile Scan UX <= 2 Clicks
      WCAG 2.1 Level AA
```

### Detailed NFR Matrix:

| NFR Category | Requirement ID | Metric & Target Standard | Measurement Tool / Validation |
| :--- | :--- | :--- | :--- |
| **Performance** | NFR-PERF-01 | Latency API response <= 200ms pada persentil P95. | JMeter / K6 Load Test |
| **Scalability** | NFR-SCAL-02 | Mampu menangani beban hingga 5.000 Requests Per Second (RPS) tanpa degradasi service. | Kubernetes HPA Autoscaling Test |
| **Security** | NFR-SEC-01 | Seluruh data Sensitif (PII) wajib dienkripsi dengan AES-256 at-rest dan TLS 1.3 in-transit. | OWASP ZAP & Security Audit |
| **Availability** | NFR-AVAIL-01 | System Uptime minimal 99.99% selama masa penyelenggaraan acara berlangsung. | UptimeRobot / Datadog Monitors |
| **Disaster Recovery** | NFR-DR-01 | Recovery Point Objective (RPO) <= 1 menit; Recovery Time Objective (RTO) <= 15 menit. | DR Failover Simulation Test |
| **Accessibility** | NFR-ACC-01 | Interface web memenuhi standar WCAG 2.1 Level AA untuk aksesibilitas pengguna disabilitas. | Lighthouse Accessibility Audit |

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Lead Requirements Engineer | Baseline FR & NFR Specification |
