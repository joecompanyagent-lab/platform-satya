# Typography, Color, & Grid System Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-UI-002 |
| **Title** | Typography, Color, and Grid System Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Product Design & UI/UX Practice |
| **Author** | Senior UI Designer |
| **Reviewer** | Frontend Lead, Lead UX Researcher |
| **Approver** | Head of UX & Product |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | UI/UX Designers, Frontend Developers, Mobile Engineers |
| **Dependencies** | [DOC-SATYA-UI-001](./01_Design_System_and_Tokens.md) |

---

## 1. Color System Palette

### 1.1 Brand & Core Slate Palette
* **Slate Dark (Primary Background)**: `#0F172A` (Slate 900)
* **Slate Light (Surface Light)**: `#F8FAFC` (Slate 50)
* **Electric Blue (Primary Brand)**: `#2563EB` (Blue 600)

### 1.2 Status & Feedback Color Palette
| Intent | HEX Code | Tailwind Class | Contrast Ratio (vs White) | Usage Context |
| :--- | :--- | :--- | :---: | :--- |
| **Success** | `#10B981` | `bg-emerald-500` | 4.6:1 (Pass AA) | Gate Scan Valid, Paid Ticket, Completed. |
| **Warning** | `#F59E0B` | `bg-amber-500` | 4.8:1 (Pass AA) | Near Capacity 90%, Unverified Payment. |
| **Danger** | `#EF4444` | `bg-red-500` | 4.5:1 (Pass AA) | Gate Scan Duplicate, Void Ticket, System Error. |

---

## 2. Typography Scale (Inter / Plus Jakarta Sans)

Font Family: `Inter`, `-apple-system`, `BlinkMacSystemFont`, `sans-serif`.

| Style Token | Font Size (px / rem) | Line Height | Weight | Usage |
| :--- | :--- | :--- | :--- | :--- |
| `Display-1` | 48px / 3.0rem | 1.1 | Bold (700) | Hero Titles, Public Portal Banners. |
| `Heading-1` | 32px / 2.0rem | 1.2 | SemiBold (600) | Section Headers, Command Center KPI Numbers. |
| `Heading-2` | 24px / 1.5rem | 1.3 | SemiBold (600) | Modal Titles, Card Headers. |
| `Body-Large` | 18px / 1.125rem | 1.5 | Regular (400) | Mobile Scan Result Overlay Names. |
| `Body-Base` | 16px / 1.0rem | 1.5 | Regular (400) | Standard Text & Form Inputs. |
| `Caption` | 12px / 0.75rem | 1.4 | Medium (500) | Timestamps, Field Hints, Status Badges. |

---

## 3. Grid System Layout Breakpoints

```mermaid
graph LR
    Mobile[Mobile: 375px - 4 Columns] --> Tablet[Tablet: 768px - 8 Columns]
    Tablet --> Desktop[Desktop: 1440px+ - 12 Columns Grid]
```

---

## 4. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior UI Designer | Baseline Typography, Color, and Grid System |
