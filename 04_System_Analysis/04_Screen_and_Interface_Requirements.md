# Screen & Interface Requirements Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-SYS-004 |
| **Title** | Screen and Interface Requirements Specification |
| **Version** | 1.1.0 |
| **Status** | Approved |
| **Owner** | Systems & Product Design Squad |
| **Author** | System Analyst & UX Designer |
| **Reviewer** | Frontend Lead, Solution Architect |
| **Approver** | Head of Product |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Frontend Developers, Mobile Engineers, UI/UX Designers, QA Testers |
| **Dependencies** | [DOC-SATYA-SYS-001](./01_Software_Requirement_Specification_SRS.md) |

---

## 1. Interface Catalog & Screen Layout Requirements

| Screen ID | Screen Name | Target Device & Resolution | Essential Visual Components | Key User Actions |
| :--- | :--- | :--- | :--- | :--- |
| **SCR-ADM-01** | Event Command Overview | Desktop (1920x1080 / 1440x900) | Live Heatmap, Gate Flow Rate Chart, Incident Log Stream, KPI Summary Cards. | Filter Zone, Dispatch Officer, Export Real-time Report. |
| **SCR-ADM-02** | CMS News & Content Editor | Desktop (1920x1080 / 1440x900) | Rich Text Editor, **"Write with AI" Button**, **"AI Enhance & WebP Compress" Uploader**, SEO Meta Live Preview Card, WhatsApp OpenGraph Card. | Bullets-to-Article, AI Lighting/Crop, Generate Meta SEO, Publish Article. |
| **SCR-MOB-01** | Mobile Scanner Main | Smartphone (375x812 iOS / Android) | High-frame camera viewfinder, Flashlight toggle, Mode Indicator (Online/Offline), Last Scan Banner. | Tap to Scan, Switch Camera, Manual Code Entry, Manual Sync. |
| **SCR-MOB-02** | Mobile Scan Result Overlay | Smartphone Screen Modal | Full screen background (Green #10B981 / Red #EF4444), Attendee Name, Tier Badge, Error Message. | Dismiss Modal, Re-scan Next, Trigger Bluetooth Print. |
| **SCR-REG-01** | Public Attendee Portal | Responsive Web (Mobile & Desktop) | Hero Banner, Multi-step Form Wizard, Dynamic Ticket Tier Cards, QR Pass Preview. | Fill Data, Select Category, Download Wallet Pass. |

---

## 2. Interactive Flow: CMS Content Editor with AI Co-Pilot

```mermaid
sequenceDiagram
    autonumber
    actor Operator as Operator / Humas
    participant Editor as SCR-ADM-02 CMS Editor
    participant AI as Satya AI Media Engine

    Operator->>Editor: Klik Tombol "Tulis Artikel dengan AI"
    Editor->>Editor: Buka Modal "Bullets-to-Article" Prompt
    Operator->>Editor: Input Poin Faktual & Pilih Tone ("Populer Warga")
    Editor-->>Operator: Render Draft Artikel 400 Kata Jurnalistik (5W+1H)
    
    Operator->>Editor: Drag & Drop Foto Kegiatan (Ukuran 8 MB Gelap)
    Editor->>AI: Trigger Auto-Lighting, Smart Crop (16:9) & WebP Compress
    AI-->>Editor: Kembalikan Foto Cerah WebP (140 KB) + Auto Alt-Text
    
    Editor->>Editor: Render Live Preview Kartu WhatsApp & Google SEO Meta
    Operator->>Editor: Klik "Publish Article"
```

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | System Analyst & UX | Initial Screen & Interface Requirements Baseline |
| 1.1.0 | 2026-08-02 | Systems & Product Design Squad | Added SCR-ADM-02: CMS News & Content Editor with AI Co-Pilot Integration |
