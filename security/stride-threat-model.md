# STRIDE Threat Model — Consent Authority

| STRIDE | Threat | Mitigation | Verification |
|---|---|---|---|
| Spoofing | Forged PDP/registry call | mTLS + OIDC JWT | `SecurityConfig` |
| Tampering | Receipt/compaction tampering | Signed receipt + WORM + append-only topic | `registry`, `testkit` |
| Repudiation | Disputed notice presentation | Immutable notice SHA-256 + `decision-logged` | `RC-NOT-002`, `RC-RCP-003` |
| Info Disclosure | PII on Kafka/unconsented push | Pseudonymous keys + `RC-GATE-001` + `gitleaks` | `eventflow_check.py`, `audit.py` |
| DoS | Roam-storm exhausting DB | Stateless CQRS PDP (`p95 <= 50ms`) | `pdp-load.k6.js` |
| EoP | Fail-open bug on error | Fail-closed `DENY` on any fault | `RC-GATE-002` tests |
