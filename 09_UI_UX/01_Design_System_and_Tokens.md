# Design System & Tokens Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-UI-001 |
| **Title** | Design System and Tokens Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Product Design & UI/UX Practice |
| **Author** | Principal Design System Lead |
| **Reviewer** | Frontend Lead, Mobile Lead |
| **Approver** | Head of UX & Product |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | UI/UX Designers, Frontend Developers, Mobile Engineers |
| **Dependencies** | [DOC-SATYA-BUS-005](./../02_Business_Analysis/05_User_Personas_and_User_Journeys.md) |

---

## 1. Design System Architecture: "Satya Design Tokens"

Design System Platform Satya bernama **Satya Design Tokens (SDT)**. SDT menyediakan konsistensi variabel visual di seluruh platform Web dan Mobile:

```json
{
  "color": {
    "brand": {
      "primary-500": { "value": "#0F172A", "type": "color" },
      "accent-500": { "value": "#3B82F6", "type": "color" },
      "success-500": { "value": "#10B981", "type": "color" },
      "danger-500": { "value": "#EF4444", "type": "color" }
    }
  },
  "spacing": {
    "space-1": { "value": "0.25rem", "type": "spacing" },
    "space-2": { "value": "0.5rem", "type": "spacing" },
    "space-4": { "value": "1.0rem", "type": "spacing" },
    "space-8": { "value": "2.0rem", "type": "spacing" }
  },
  "radii": {
    "radius-sm": { "value": "4px", "type": "borderRadius" },
    "radius-md": { "value": "8px", "type": "borderRadius" },
    "radius-full": { "value": "9999px", "type": "borderRadius" }
  }
}
```

---

## 2. Token Export Pipeline

```mermaid
flowchart LR
    FigmaToken[Figma Design Tokens] --> StyleDictionary[Style Dictionary Engine]
    StyleDictionary -->|Build| CSSVars[CSS Custom Properties - Next.js]
    StyleDictionary -->|Build| TailwaindTheme[Tailwind CSS Theme Config]
    StyleDictionary -->|Build| TSConst[TypeScript Tokens Object]
    StyleDictionary -->|Build| RNStyle[React Native StyleSheet]
```

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Principal Design System Lead | Baseline Design System & Tokens Specification |
