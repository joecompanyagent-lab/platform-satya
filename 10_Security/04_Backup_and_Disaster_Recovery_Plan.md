# Backup & Disaster Recovery Plan Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-SEC-004 |
| **Title** | Backup and Disaster Recovery Plan Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | SRE & Business Continuity Squad |
| **Author** | Principal Site Reliability Engineer |
| **Reviewer** | Lead Infrastructure Architect, CISO |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | SREs, DevOps Engineers, System Administrators, Operations Leads |
| **Dependencies** | [DOC-SATYA-ARCH-004](./../06_Solution_Architecture/04_Infrastructure_Architecture.md) |

---

## 1. Recovery Metrics & Objectives

* **Recovery Point Objective (RPO)**: **≤ 1 Menit** (Maksimal toleransi kehilangan data transaksi).
* **Recovery Time Objective (RTO)**: **≤ 15 Menit** (Maksimal waktu pemulihan sistem pasca insiden bencana).

---

## 2. Backup Strategy Architecture

```mermaid
graph TD
    subgraph Active Primary Cloud Zone (ap-southeast-1)
        PostgresPrimary[(PostgreSQL Primary DB)]
        PostgresPrimary -->|WAL Streaming Continuous| LocalSnapshot[Snapshot Database 6-Jam]
    end

    subgraph Cold Standby Disaster Recovery Zone (ap-southeast-3)
        CrossRegionS3[(S3 Glacier Cross-Region Vault)]
        PostgresStandby[(RDS Standby Read Replica)]
    end

    LocalSnapshot -->|Encrypted Transfer| CrossRegionS3
    PostgresPrimary -->|Async Replication| PostgresStandby
```

### Backup Execution Matrix:

| Data Target | Backup Mechanism | Frequency | Storage Location | Retention Period |
| :--- | :--- | :--- | :--- | :--- |
| **PostgreSQL DB (OLTP)** | Automated Continuous WAL + EBS Snapshot | Continuous WAL / Snapshot 6-Jam | AWS S3 Multi-AZ | 35 Hari |
| **Audit & Log Trails** | S3 Object Lock (WORM) | Real-time Streaming | AWS S3 Glacier Vault | 7 Tahun (Legal Compliance) |
| **Kubernetes State (Velero)**| Cluster Manifest Backup | Daily midnight | Cross-Region S3 | 30 Hari |

---

## 3. Disaster Recovery Failover Procedure (RTO < 15m)

1. **Incident Detection**: Automated Alerting via Datadog triggers if Primary Region Availability < 10% for 3 consecutive minutes.
2. **DNS Failover Execution**: Route 53 Health Check automatically switches DNS Traffic Steering to Secondary DR Region.
3. **Standby DB Promotion**: Promote Cross-Region Standby Postgres Replica to Read-Write Primary Mode via AWS CLI / Terraform script.
4. **Traffic Verification**: SRE On-call verifies API Health Check `/healthz` status 200 OK.

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Principal SRE | Baseline Backup & DR Specification |
