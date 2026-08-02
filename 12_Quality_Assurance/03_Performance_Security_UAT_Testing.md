# Performance, Security, & UAT Testing Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-QA-003 |
| **Title** | Performance, Security, and UAT Testing Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Quality Assurance & Security Practice |
| **Author** | Senior Performance & Security QA |
| **Reviewer** | CISO, Lead Architect |
| **Approver** | CTO & Head of Product |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | QA Testers, DevOps, Security Engineers, Business Stakeholders |
| **Dependencies** | [DOC-SATYA-QA-001](./01_Test_Strategy_and_Test_Plan.md) |

---

## 1. Performance & Load Testing Specification (k6 Script)

* **Target Throughput**: 5,000 Requests Per Second (RPS) pada API Pemindaian Gate.
* **Target Latency**: P95 ≤ 200ms; P99 ≤ 500ms.

```javascript
// k6 Load Test Script Example (Performance Benchmark)
import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '2m', target: 1000 }, // Ramp-up to 1,000 VU
    { duration: '5m', target: 5000 }, // Peak Load 5,000 VU
    { duration: '2m', target: 0 },    // Ramp-down
  ],
  thresholds: {
    http_req_duration: ['p(95)<200'], // 95% of requests must complete below 200ms
    http_req_failed: ['rate<0.01'],   // Error rate strictly less than 1%
  },
};

export default function () {
  const payload = JSON.stringify({ ticket_code: 'HMAC_TEST_PAYLOAD' });
  const params = { headers: { 'Content-Type': 'application/json' } };
  const res = http.post('https://staging-api.satya.event.id/v1/scan/verify', payload, params);
  check(res, { 'status is 200': (r) => r.status === 200 });
  sleep(0.1);
}
```

---

## 2. User Acceptance Testing (UAT) Sign-off Criteria

Setiap rilis versi Platform Satya wajib mendapatkan tanda tangan persetujuan (*Sign-off*) UAT dari perwakilan pemangku kepentingan bisnis:

| Stakeholder Role | UAT Scope Focus | Sign-off Mandatory Standard |
| :--- | :--- | :--- |
| **Event Operations Lead** | Pemindaian gate, cetak badge, & penanganan antrean. | Zero blocker pada simulasi pemindaian 500 tiket. |
| **Finance Manager** | Pengajuan & persetujuan reimbursement anggaran. | Akurasi kalkulasi ledger 100% pasca audit. |
| **Executive Director** | Live Command Center dashboard & analytics. | Visualisasi realtime tanpa *lag* visual. |

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior Performance QA | Baseline Performance, Security & UAT Specification |
