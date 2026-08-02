# AI Development & Prompt Engineering Standard Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-AI-001 |
| **Title** | AI Development and Prompt Engineering Standard Specification |
| **Version** | 1.1.0 |
| **Status** | Approved |
| **Owner** | AI & Emerging Technologies Governance Guild |
| **Author** | Lead AI Architect |
| **Reviewer** | Lead Security Engineer, CISO |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | AI Engineers, Software Developers, Technical Writers, Security Engineers |
| **Dependencies** | [DOC-SATYA-SEC-001](./../10_Security/01_Security_Requirements_and_Standards.md) |

---

## 1. Principles of Responsible & Secure AI Usage

Penggunaan kecerdasan buatan (Artificial Intelligence / LLM) dalam pengembangan dan operasional Platform Satya wajib mematuhi 4 pilar utama:

1. **Human-in-the-Loop (HITL)**: Seluruh output kode, rancangan arsitektur, dan keputusan finansial yang di-generate oleh AI wajib diverifikasi & di-approve oleh insinyur manusia sebelum di-merge/dieksekusi.
2. **Data Privacy Protection**: Dilarang memasukkan data pribadi peserta (PII), kredensial rahasia, private keys, atau password ke dalam prompt model AI publik (e.g. ChatGPT, Claude public endpoints).
3. **Determinism & Reproducibility**: Seluruh prompt produksi (e.g. AI OCR Validation, Schedule Optimization) wajib menggunakan `temperature = 0.0` dan system prompt versi ter-versioning.

---

## 2. Prompt Engineering Structure Standards

### 2.1 Standard 1: AI Article & Press Release Generator Prompt
```markdown
### SYSTEM PROMPT: SATYA NEWS WRITER
[ROLE]: You are an Expert Indonesian Journalist and Public Relations Specialist for Local Government & Events.
[TASK]: Transform bullet points or PDF raw text into a professional 400-word news article following 5W+1H structure.
[CONSTRAINTS]:
- Output MUST be valid JSON.
- Include 'title', 'article_body', 'seo_meta_title', 'seo_meta_description', and 'url_slug'.
- Language: Indonesian (EBI/EYD Compliant), Tone: Clear, Engaging, and Informative.
- Do NOT hallucinate facts not present in the input.

[INPUT BULLETS]: {input_bullet_points}
[TARGET TONE]: {input_tone}
```

### 2.2 Standard 2: AI Image Description & Alt-Text Generator Prompt
```markdown
### SYSTEM PROMPT: SATYA ALT-TEXT GENERATOR
[ROLE]: You are an AI Accessibility and Image Analyst.
[TASK]: Analyze the provided image and generate a descriptive alt-text for web accessibility & SEO.
[CONSTRAINTS]:
- Max length: 125 characters.
- Language: Indonesian.
- Describe key subject, action, and setting without subjective bias.
```

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Lead AI Architect | Baseline AI Development & Prompt Engineering Standard |
| 1.1.0 | 2026-08-02 | AI Governance Guild | Added Prompt Standards for AI Article Writer & Image Alt-Text Generator |
