# CI/CD Pipeline Specification

| Attribute | Detail |
| :--- | :--- |
| **Document ID** | DOC-SATYA-OPS-001 |
| **Title** | CI/CD Pipeline Specification |
| **Version** | 1.0.0 |
| **Status** | Approved |
| **Owner** | DevOps & Site Reliability Practice |
| **Author** | Lead DevOps Engineer |
| **Reviewer** | Lead Architect, Security Engineer |
| **Approver** | CTO |
| **Effective Date** | 2026-08-02 |
| **Target Audience** | DevOps Engineers, Software Developers, Release Managers, SREs |
| **Dependencies** | [DOC-SATYA-DEV-001](./../11_Development_Governance/01_Development_Workflow_and_Git_Strategy.md) |

---

## 1. Automated Pipeline Stages Workflow (GitHub Actions / GitLab CI)

```mermaid
flowchart LR
    Commit[Git Push / PR] --> Stage1[Stage 1: Lint & Code Style]
    Stage1 --> Stage2[Stage 2: Unit Test & Coverage]
    Stage2 --> Stage3[Stage 3: SonarQube & SAST Scan]
    Stage3 --> Stage4[Stage 4: Build OCI Container Image]
    Stage4 --> Stage5[Stage 5: Trivy Container Vulnerability Scan]
    Stage5 --> Stage6[Stage 6: Helm Deploy to Staging K8s]
    Stage6 --> Stage7[Stage 7: E2E Regression Smoke Tests]
    Stage7 --> Stage8[Stage 8: Production Blue/Green Swap]
```

---

## 2. GitHub Actions Workflow Configuration Spec

```yaml
name: Satya Core CI/CD Pipeline

on:
  push:
    branches: [ main ]
  pull_request:
    branches: [ main ]

jobs:
  test-and-lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: '1.22'
      - name: Run Linter
        run: golangci-lint run ./...
      - name: Run Unit Tests
        run: go test -v -race -coverprofile=coverage.out ./...

  build-and-push:
    needs: test-and-lint
    runs-on: ubuntu-latest
    steps:
      - name: Build OCI Image
        run: docker build -t satya-scan-service:${{ github.sha }} .
      - name: Container Security Scan
        uses: aquasecurity/trivy-action@master
        with:
          image-ref: 'satya-scan-service:${{ github.sha }}'
          exit-code: '1'
          severity: 'CRITICAL,HIGH'
```

---

## 3. Document Revision History

| Version | Date | Author | Description of Change |
| :--- | :--- | :--- | :--- |
| 1.0.0 | 2026-08-02 | Lead DevOps Engineer | Baseline CI/CD Pipeline Specification |
