# Conceptual & Logical Data Model Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-DB-001 |
| **Title** | Conceptual and Logical Data Model Specification |
| **Version** | 1.1.0 |
| **Status** | Approved |
| **Owner** | Database Architecture Squad |
| **Author** | Principal Database Architect |
| **Reviewer** | Solution Architect, Lead Backend Developer |
| **Approver** | Chief Architect |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Database Engineers, Software Engineers, Data Engineers, System Analysts |
| **Dependencies** | [DOC-SATYA-SYS-005](./../04_System_Analysis/05_Data_Requirements_Specification.md) |

---

## 1. Conceptual Data Model (CDM)

Model Konseptual Platform Satya mengintegrasikan entitas operasional acara dengan entitas hirarki wilayah administrasi pemerintahan (Provinsi, Kabupaten/Kota, Kecamatan, Desa/Kelurahan Sesuai Permendagri 58/2021, SPBE Perpres 95/2018, dan SIPD Permendagri 70/2019):

```mermaid
graph TD
    PROVINCE[ref_provinces - Provinsi] -->|membawahi| REGENCIES[ref_regencies - Kab/Kota]
    REGENCIES -->|membawahi| DISTRICTS[ref_districts - Kecamatan]
    DISTRICTS -->|membawahi| VILLAGES[ref_villages - Desa/Kelurahan]
    
    VILLAGES -->|lokasi wilayah| AGENCIES[government_agencies - OPD/Kantor Desa]
    VILLAGES -->|demografi| DEMOGRAPHICS[village_demographics - Profil SID]
    
    AGENCIES -->|layanan publik| SERVICES[public_services - Layanan SPBE]
    AGENCIES -->|keterbukaan info| DISCLOSURES[public_information_disclosures - PPID]
    
    AGENCIES -->|manages| ORGANIZATION[Organization / Host]
    ORGANIZATION -->|manages| EVENT[Event]
    EVENT -->|offers| TICKET_TIER[Ticket Tier]
    EVENT -->|divides into| VENUE_ZONE[Venue Zone]
    ATTENDEE[Attendee] -->|registers for| TICKET[Ticket]
    TICKET_TIER -->|classifies| TICKET
    TICKET -->|generates| CHECKIN_LOG[Check-in Log]
    VENUE_ZONE -->|records| CHECKIN_LOG
```

---

## 2. Logical Data Model (LDM)

Model Logikal mentransformasikan CDM ke dalam struktur ter-normalisasi (Third Normal Form - 3NF):

```mermaid
erDiagram
    REF_PROVINCES {
        string province_code PK "2 Digit Kemendagri"
        string province_name
        string capital_city
    }

    REF_REGENCIES {
        string regency_code PK "4 Digit Kemendagri"
        string province_code FK
        string regency_name
        string administrative_type
    }

    REF_DISTRICTS {
        string district_code PK "6 Digit Kemendagri"
        string regency_code FK
        string district_name
    }

    REF_VILLAGES {
        string village_code PK "10 Digit Kemendagri"
        string district_code FK
        string village_name
        string village_type
        string postal_code
    }

    GOVERNMENT_AGENCIES {
        uuid agency_id PK
        string agency_code UK
        string agency_name
        string level_tier
        string village_code FK
        string address
    }

    PUBLIC_SERVICES {
        uuid service_id PK
        uuid agency_id FK
        string service_name
        string service_category
        integer processing_time_days
        boolean is_online_service
    }

    VILLAGE_DEMOGRAPHICS {
        uuid demographic_id PK
        string village_code FK
        integer year_period
        integer total_population
        integer male_count
        integer female_count
        integer total_households
    }

    PUBLIC_DISCLOSURES {
        uuid disclosure_id PK
        uuid agency_id FK
        string info_type
        string title
        string file_attachment_url
        timestamp published_at
    }

    EVENTS {
        uuid event_id PK
        uuid agency_id FK
        string title
        timestamp start_time
        timestamp end_time
        string status
    }

    TICKETS {
        uuid ticket_id PK
        uuid event_id FK
        string ticket_code UK
        string status
    }

    REF_PROVINCES ||--o{ REF_REGENCIES : contains
    REF_REGENCIES ||--o{ REF_DISTRICTS : contains
    REF_DISTRICTS ||--o{ REF_VILLAGES : contains
    REF_VILLAGES ||--o{ GOVERNMENT_AGENCIES : locates
    REF_VILLAGES ||--o{ VILLAGE_DEMOGRAPHICS : tracks
    GOVERNMENT_AGENCIES ||--o{ PUBLIC_SERVICES : provides
    GOVERNMENT_AGENCIES ||--o{ PUBLIC_DISCLOSURES : publishes
    GOVERNMENT_AGENCIES ||--o{ EVENTS : hosts
    EVENTS ||--o{ TICKETS : issues
```

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Principal Database Architect | Baseline Conceptual & Logical Data Model |
| 1.1.0 | 2026-08-02 | Database Architecture Squad | Embedded Regional & Village Government Mandatory Entities (Permendagri 58/2021, SPBE, SIPD) |
