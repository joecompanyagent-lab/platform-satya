# Deployment Guide & Rollback Strategy Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-OPS-002 |
| **Title** | Deployment Guide and Rollback Strategy Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | DevOps & Site Reliability Practice |
| **Author** | Principal Release Engineer |
| **Reviewer** | Lead Architect, Operations Manager |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | DevOps Engineers, SREs, Release Managers, System Administrators |
| **Dependencies** | [DOC-SATYA-OPS-001](./01_CICD_Pipeline_Specification.md) |

---

## 1. Zero-Downtime Blue/Green Deployment Strategy

Platform Satya menggunakan mekanisme **Blue/Green Deployment** pada Kubernetes untuk menjamin *zero downtime* saat rilis versi baru:

```mermaid
graph TD
    subgraph Ingress Traffic Router
        Ingress[NGINX Ingress Controller]
    end

    subgraph Active Blue Service (v1.0.0)
        BluePod[Pods Active Traffic 100%]
    end

    subgraph New Green Service (v1.1.0)
        GreenPod[Pods Warm-up State 0%]
    end

    Ingress -->|Production Route 100%| BluePod
    Ingress -.->|Switch Route 100% after Health Pass| GreenPod
```

---

## 2. Automated Rollback Trigger Matrix

Jika dalam **15 menit pertama** pasca deployment ditemukan indikator berikut, sistem ArgoCD / Helm otomatis memicu **Immediate Automated Rollback**:

| Monitoring Indicator | Alert Metric Threshold | Automated Action |
| :--- | :--- | :--- |
| **HTTP 5xx Error Rate** | `> 0.5%` dari total rilis traffic. | Instant Rollback to previous Blue Image tag. |
| **P95 Latency Spike** | `> 500 ms` selama 3 menit berturut-turut. | Instant Traffic Router Switch back to Blue. |
| **Pod CrashLoopBackOff** | `> 0` healthy pods in Green cluster. | Cancel Deployment Pipeline & trigger PagerDuty. |

---

## 3. Manual Rollback Command

```bash
# Emergency Rollback Execution Command (ArgoCD / Helm)
helm rollback satya-core-services 104 --namespace satya-core
kubectl rollout status deployment/satya-scan-service -n satya-core
```

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Principal Release Engineer | Baseline Deployment Guide & Rollback Strategy |
