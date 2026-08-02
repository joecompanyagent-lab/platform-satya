# Component Library & Guidelines Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-UI-003 |
| **Title** | Component Library and Guidelines Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Frontend Architecture & UI Practice |
| **Author** | Senior Frontend UI Engineer |
| **Reviewer** | UI/UX Lead, Lead QA |
| **Approver** | Head of Product |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Frontend Developers, Mobile Developers, UI Designers |
| **Dependencies** | [DOC-SATYA-UI-002](./02_Typography_Color_Grid_System.md) |

---

## 1. Core Component Guidelines

### 1.1 Button Component (`<SatyaButton />`)
* **Variants**: `Primary` (Solid Blue), `Secondary` (Outline), `Danger` (Solid Red), `Ghost` (Transparent).
* **States**: `Default`, `Hover`, `Active`, `Focus-Visible`, `Loading` (with Spinner), `Disabled`.
* **Touch Target**: Height minimal **48px** di Mobile; **40px** di Desktop.

### 1.2 Status Badge Component (`<SatyaBadge />`)
* **Variants**: `Success` (Green pill), `Warning` (Amber pill), `Danger` (Red pill), `Neutral` (Slate pill).
* **Visual Structure**: Left-aligned 8px status indicator dot + Capitalized Label.

### 1.3 Scan Result Fullscreen Modal (`<ScanResultModal />`)
* **Purpose**: Menampilkan visual instant saat petugas memindai tiket di venue.
* **Interactive Behavior**:
  - Auto-dismiss setelah **1.5 detik** jika status `VALID`.
  - Tetap di layar dengan tombol "Clear / Dismiss" manual jika status `DUPLICATE` atau `INVALID`.

---

## 2. Component State Lifecycle

```mermaid
stateDiagram-v2
    [*] --> Idle: Mount Component
    Idle --> Hover: User Pointer Hover
    Idle --> Focused: Keyboard Tab Focus
    
    state Interactive {
        Idle --> Loading: Click / Submit Action
        Loading --> Success: Async API Resolve
        Loading --> Error: Async API Reject
    }

    Success --> Idle: Auto Reset
    Error --> Idle: User Retry
```

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior Frontend UI Engineer | Baseline Component Library Specifications |
