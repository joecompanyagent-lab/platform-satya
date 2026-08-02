# Infrastructure Architecture Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-ARCH-004 |
| **Title** | Infrastructure Architecture Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Infrastructure & DevOps Practice |
| **Author** | Lead Infrastructure Architect |
| **Reviewer** | Solution Architect, Lead Security Engineer |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | DevOps Engineers, Site Reliability Engineers (SRE), Security Engineers |
| **Dependencies** | [DOC-SATYA-ARCH-001](./01_High_Level_Architecture_HLA.md) |

---

## 1. Network & VPC Topology Architecture

Infrastruktur Platform Satya dikonfigurasi dalam arsitektur **Isolated Multi-Tier VPC**:

```mermaid
graph TD
    subgraph Internet Perimeter
        IGW[Internet Gateway]
    end

    subgraph VPC Domain (10.100.0.0/16)
        subgraph Public Subnets (10.100.1.0/24 & 10.100.2.0/24)
            ALB[Application Load Balancers]
            NAT[NAT Gateways]
        end

        subgraph Application Private Subnets (10.100.10.0/24 & 10.100.11.0/24)
            EKS[AWS EKS Kubernetes Worker Nodes]
        end

        subgraph Database Isolated Subnets (10.100.20.0/24 & 10.100.21.0/24)
            RDS[(PostgreSQL Multi-AZ Master & Replica)]
            Redis[(ElastiCache Redis Cluster)]
        end
    end

    IGW --> ALB
    ALB --> EKS
    EKS --> NAT
    NAT --> IGW
    EKS --> RDS
    EKS --> Redis
```

---

## 2. Capacity Planning & Compute Specifications

| Service / Resource | Compute Type | Minimum Specs per Instance | Scaling Threshold (HPA) | Target Peak Capacity |
| :--- | :--- | :--- | :--- | :--- |
| **Kubernetes Worker Nodes** | AWS EC2 `m6i.xlarge` | 4 vCPU, 16 GB RAM | Auto-scale node group (3 to 15 nodes) | 60 vCPU / 240 GB RAM |
| **PostgreSQL Main DB** | AWS RDS `db.r6g.xlarge` | 4 vCPU, 32 GB RAM, 500GB Provisioned IOPS (gp3) | Multi-AZ Failover + Read Replica Scale | 10,000 IOPS |
| **Redis Cache Cluster** | AWS ElastiCache `cache.r6g.large` | 2 Nodes, 13.07 GB RAM per node | Auto-failover Cluster Mode | 26 GB Cluster RAM |

---

## 3. Disaster Recovery Infrastructure Setup

* **Primary Region**: AWS `ap-southeast-1` (Singapore / Jakarta Zone Primary).
* **Secondary Disaster Recovery (DR) Region**: AWS `ap-southeast-3` (Jakarta Secondary Zone / Cross-Region Standby).
* **Sync Strategy**: Asynchronous RDS Cross-Region Read Replica dengan pencatatan status WAL terus-menerus.

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Lead Infrastructure Architect | Baseline Infrastructure Architecture |
