# User Stories & Acceptance Criteria

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-SYS-003 |
| **Title** | User Stories and Acceptance Criteria Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | Agile Product Squad |
| **Author** | Agile Business Analyst / Scrum Master |
| **Reviewer** | Product Manager, Lead QA |
| **Approver** | Head of Engineering |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | Software Developers, QA Engineers, Product Managers |
| **Dependencies** | [DOC-SATYA-SYS-002](./02_Use_Case_Specifications.md) |

---

## 1. User Story Format Standards

Setiap User Story ditulis menggunakan format standar:
> **As a** `<Role>`, **I want to** `<Capability>`, **So that** `<Business Benefit>`.
> 
> Dilengkapi dengan Acceptance Criteria menggunakan sintaks **Gherkin (Given-When-Then)**.

---

## 2. Core User Stories Backlog

### US-ACC-01: Offline Ticket Scanning
* **Story**: As a **Field Officer**, I want to **scan attendee ticket QR codes even without internet connectivity**, So that **entry gate queues move smoothly without bottleneck**.
* **Acceptance Criteria**:
  ```gherkin
  Scenario: Successful Ticket Validation in Offline Mode
    Given the Mobile Scanner App is in offline mode with pre-downloaded event DB
    And a valid attendee QR code is presented
    When the Field Officer scans the QR code
    Then the app should validate the ticket in less than 200 milliseconds
    And display a full-screen green success visual with audio chime
    And update local SQLite record status to "CHECKED_IN"
    And queue the scan log payload for background cloud synchronization
  ```

### US-REG-02: Instant E-Ticket Issuance
* **Story**: As an **Event Attendee**, I want to **receive my QR E-Ticket immediately after registration**, So that **I can save it to my mobile wallet or WhatsApp for gate entry**.
* **Acceptance Criteria**:
  ```gherkin
  Scenario: Instant QR Code Delivery via WhatsApp & Email
    Given an attendee completes the registration form with valid email and phone
    When the attendee clicks "Submit Registration"
    Then the system should generate a dynamic HMAC QR code
    And send an email with PDF E-Ticket within 3 seconds
    And trigger WhatsApp notification API with instant QR image
  ```

### US-CMD-03: Real-Time Gate Occupancy Alert
* **Story**: As an **Event Director**, I want to **see live occupancy heatmaps on the command dashboard**, So that **I can redirect field officers if a venue zone gets overcrowded**.
* **Acceptance Criteria**:
  ```gherkin
  Scenario: Trigger Overcapacity Warning Alert
    Given Zone A venue capacity limit is set to 1,000 attendees
    When live checked-in count reaches 950 (95% threshold)
    Then the command dashboard should flash an amber warning alert
    And play a warning tone on the command center console
    And push an automated dispatch notification to Zone A Officer App
  ```

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Scrum Master | Initial User Stories & Acceptance Criteria Baseline |
