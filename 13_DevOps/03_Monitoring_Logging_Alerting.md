# Monitoring, Logging, & Alerting Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-OPS-003 |
| **Title** | Monitoring, Logging, and Alerting Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | DevOps & Site Reliability Practice |
| **Author** | Lead SRE |
| **Reviewer** | Security Lead, Infrastructure Lead |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | SREs, DevOps Engineers, System Administrators, Operations Leads |
| **Dependencies** | [DOC-SATYA-ARCH-004](./../06_Solution_Architecture/04_Infrastructure_Architecture.md) |

---

## 1. Observability Stack Architecture (Prometheus, Grafana, Loki, OpenTelemetry)

```mermaid
flowchart LR
    subgraph Microservices Cluster
        AppPods[K8s Pods / Golang Services]
    end

    subgraph Collection Layer
        OTel[OpenTelemetry Collector]
        Prometheus[Prometheus Server]
        FluentBit[FluentBit Log Collector]
    end

    subgraph Visualization & Alerting
        Grafana[Grafana Dashboards]
        Loki[Loki Log Aggregator]
        PagerDuty[PagerDuty / Slack Alerting]
    end

    AppPods -->|Traces & Metrics| OTel
    AppPods -->|Logs| FluentBit
    OTel --> Prometheus
    FluentBit --> Loki
    Prometheus --> Grafana
    Loki --> Grafana
    Prometheus -->|Rule Trigger| PagerDuty
```

---

## 2. The Four Golden Signals Monitoring Setup

1. **Latency**: Waktu yang dibutuhkan untuk memroses request (P50, P90, P95, P99).
2. **Traffic**: Jumlah permintaan per detik (RPS) pada API Gateway & Microservices.
3. **Errors**: Tingkat kegagalan respon HTTP (Rate HTTP 5xx & 4xx).
4. **Saturation**: Tingkat konsumsi CPU, Memory, Disk IOPS, dan DB Connection Pool.

---

## 3. Incident Severity Alert Escalation Matrix

| Alert Severity | Trigger Condition | Notification Channel | SLA Initial Response |
| :--- | :--- | :--- | :--- |
| **P1 - CRITICAL** | API Scan down / Error rate > 5% / DB Master Failover. | PagerDuty Phone Call + SMS + Slack `#incident-p1` | **< 5 Menit** |
| **P2 - HIGH** | P95 Latency > 500ms / Memory node > 85%. | PagerDuty Push + Slack `#incident-p2` | **< 15 Menit** |
| **P3 - MEDIUM** | Single Pod Restart / Offline sync queue pending > 100. | Slack `#ops-alerts` | **< 1 Jam** |
| **P4 - LOW** | Disk usage > 70% / SSL cert expires in 30 days. | Email Ticket / Slack `#ops-info` | **< 24 Jam** |

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Lead SRE | Baseline Monitoring, Logging & Alerting Specification |
