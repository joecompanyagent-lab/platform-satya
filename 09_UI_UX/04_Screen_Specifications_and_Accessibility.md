# Screen Specifications & Accessibility Guidelines

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-UI-004 |
| **Title** | Screen Specifications and Accessibility Guidelines |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Accessibility & UX Practice |
| **Author** | Accessibility Specialist & UX Lead |
| **Reviewer** | Frontend Lead, QA Lead |
| **Approver** | Head of Product |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Frontend Engineers, Mobile Engineers, QA Testers, UI Designers |
| **Dependencies** | [DOC-SATYA-UI-003](./03_Component_Library_and_Guidelines.md) |

---

## 1. Web Content Accessibility Guidelines (WCAG 2.1 Level AA) Compliance

Seluruh antarmuka web dan mobile Platform Satya wajib mematuhi standar **WCAG 2.1 Level AA**:

1. **Perceivable**:
   - Seluruh gambar & icon memiliki `alt` text atau `aria-label` yang deskriptif.
   - Text Contrast Ratio minimal **4.5:1** (Normal Text) dan **3:1** (Large Text / Icons).
2. **Operable**:
   - 100% navigasi antarmuka web dapat dioperasikan penuh via **Keyboard Navigation** (Tab, Shift+Tab, Enter, Escape).
   - Dynamic Focus Indicator (`outline: 2px solid #2563EB`) terlihat jelas.
3. **Understandable**:
   - Pesan kesalahan form menampilkan teks instruktif yang jelas (*"Email wajib diisi dengan format user@domain.com"*).
4. **Robust**:
   - Menggunakan elemen HTML5 Semantic (`<header>`, `<nav>`, `<main>`, `<section>`, `<article>`, `<footer>`).

---

## 2. Accessibility Testing Matrix

| Feature Module | Test Method | Target Tool | Passing Criteria |
| :--- | :--- | :--- | :--- |
| **Public Registration** | Automated Audit | Google Lighthouse | Accessibility Score **100/100**. |
| **Command Dashboard** | Screen Reader Test | NVDA (Windows) / VoiceOver (Mac) | Screen reader membacakan perubahan live data WebSocket dengan `aria-live="polite"`. |
| **Mobile Scanner** | Touch Target Audit | Android Accessibility Scanner | 0 touch target violations (< 48x48 dp). |

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Accessibility Specialist | Baseline Screen Specifications & Accessibility |
