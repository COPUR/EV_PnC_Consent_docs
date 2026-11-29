# AWS Well-Architected Review — Consent Authority

- **Operational Excellence:** Automated `ci-auditor`, `ci-reviewer`, `ci-approver`, 31-req Gherkin conformance suite.
- **Security:** Isolated HSM/KMS partition (`TR-18`), WORM storage (`RC-RCP-002`), fail-closed PDP (`RC-GATE-002`), see [stride-threat-model.md](../security/stride-threat-model.md).
- **Reliability:** CQRS read/write split + dual Türkiye DC (`RPO <= 5m`, `RTO <= 1h`).
- **Performance Efficiency:** L1/Redis PDP read model serving `2,000 req/s` at `p95 <= 50 ms`.
- **Cost Optimization:** Mandatory `project=consent, component, env, owner` tags.
- **Sustainability:** Event-driven invalidation + cold tiering after 13 months.
