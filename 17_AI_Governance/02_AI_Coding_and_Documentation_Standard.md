# AI Coding & Documentation Standard Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-AI-002 |
| **Title** | AI Coding and Documentation Standard Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | AI & Engineering Practice |
| **Author** | Senior AI Software Engineer |
| **Reviewer** | Lead Developer, Technical Writer Lead |
| **Approver** | Head of Engineering |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | All Software Engineers, Technical Writers, QA Engineers |
| **Dependencies** | [DOC-SATYA-DEV-004](./../11_Development_Governance/04_Coding_Standards_and_Folder_Structure.md) |

---

## 1. Rules for AI-Generated Code Integration

Insinyur perangkat lunak diperbolehkan menggunakan AI Coding Assistants (e.g. Antigravity, GitHub Copilot) dengan aturan ketat:

1. **No Blind Trust**: Kode yang dihasilkan AI **wajib ditinjau ulang** baris demi baris. Ketiadaan *memory leak*, *race condition*, atau *unhandled errors* harus dibuktikan dengan Unit Test.
2. **License Compliance Audit**: Kode buatan AI tidak boleh mengandung cuplikan bermasalah dengan lisensi copyleft (GPL/AGPL).
3. **Traceability Tagging**: Setiap fungsi utama yang dibuat dengan bantuan AI wajib ditandai dengan komentar khusus:
   ```go
   // AI-assisted: Validated by @rahmat-dev on 2026-08-02
   // Unit Test Coverage: 92%
   func DecryptHMACPayload(rawToken string, secretKey []byte) (*TicketClaim, error) { ... }
   ```

---

## 2. Rules for AI-Generated Documentation

1. **Fact-Checking**: Seluruh diagram Mermaid, nama endpoint, dan skema database pada dokumen yang di-generate AI wajib diverifikasi kesesuainnya dengan repositori asli.
2. **Metadata Integrity**: Header metadata (ID Dokumen, Versi, Author, Approver) wajib valid dan sesuai standar organisasi.

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Senior AI Software Engineer | Baseline AI Coding & Documentation Standard |
