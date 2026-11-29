# Roaming Consent Specification (`RC-*` Catalogue)

| ID | Capability | Normative Requirement | Primary Verifier / Owner |
|---|---|---|---|
| `RC-CAT-001` | Purpose Catalogue | Versioned purpose definitions (`roaming.authorize`, `roaming.token_sync`, `roaming.cdr_settlement`, `pnc.contract_provisioning`, `analytics.pseudonymous`, `loyalty.profiling`). | `EV_PnC_Consent_registry` |
| `RC-CAT-002` | Data Category Taxonomy | Strict data category registry (`EMAID`, `TOKEN_UID`, `SESSION_TELEMETRY`, `CDR_BILLING`, `PSEUDONYMOUS_TRIP`). | `EV_PnC_Consent_registry` |
| `RC-CAT-003` | Hub & Partner Registry | Registered roaming hubs (`HUBJECT`, `GIREVE`, `ECHX`) with jurisdiction and role metadata. | `EV_PnC_Consent_registry` |
| `RC-NOT-001` | Layered KVKK Notice Versioning | Immutable TR/EN layered privacy notices with content SHA-256 hash per version. | `EV_PnC_Consent_registry` |
| `RC-NOT-002` | Pre-Grant Notice Presentation Proof | Grant creation requires reference to an active, unretired notice version. | `EV_PnC_Consent_registry` |
| `RC-NOT-003` | Material Change Re-Consent Flag | Material purpose/recipient changes mark superseded notice grants as requiring renewal. | `EV_PnC_Consent_registry` |
| `RC-GRT-001` | Granular Per-Hub Per-Purpose Grant | Drivers grant consent independently per `(driverRef, hubId, purposeKey)` tuple. | `EV_PnC_Consent_registry` |
| `RC-GRT-002` | No Bundled Mandatory Marketing/Profiling | Core charging/roaming never requires `loyalty.profiling` opt-in. | `EV_PnC_Consent_registry` |
| `RC-GRT-003` | Explicit Expiry & Renewal | Time-bounded grants transition automatically to `EXPIRED` after `expiresAt`. | `EV_PnC_Consent_registry` |
| `RC-GRT-004` | Idempotent Grant Mutation | Duplicate grant command keys replay safely without duplicate outbox events. | `EV_PnC_Consent_registry` |
| `RC-GRT-005` | Single Writer on `ev.consent.*` | Only `consent-registry` writes `ev.consent.grant-changed.v1` and `ev.consent.grant-event-logged.v1`. | `EV_PnC_Consent_registry` |
| `RC-RCP-001` | Kantara-Aligned Signed Receipt | Every grant/revocation produces a tamper-evident SHA-256/HMAC receipt. | `EV_PnC_Consent_registry` |
| `RC-RCP-002` | WORM Audit Retention (>=13 Months) | Receipts and transition events are retained in WORM storage for at least 395 days. | `EV_PnC_Consent_infra` |
| `RC-RCP-003` | Driver Receipt Verification Endpoint | Drivers can retrieve and verify cryptographic integrity of issued receipts. | `EV_PnC_Consent_registry` |
| `RC-SFG-001` | KVKK Art. 9 Cross-Border Safeguard Check | Cross-border hub transfers (`DE`, `FR`, `NL`) require an active registered legal safeguard. | `EV_PnC_Consent_decision` |
| `RC-SFG-002` | Immediate Safeguard Suspension Kill-Switch | Suspending a hub safeguard immediately flips PDP decisions for that hub to `DENY`. | `EV_PnC_Consent_decision` |
| `RC-SFG-003` | Safeguard Expiry Enforcement | Expired cross-border transfer undertakings fail closed at evaluation time. | `EV_PnC_Consent_decision` |
| `RC-RGT-001` | KVKK Art. 11 Subject Access Export | Structured machine-readable export of all grants, receipts, and recent decisions for a driver. | `EV_PnC_Consent_registry` |
| `RC-RGT-002` | Right to Erasure / Pseudonymous Tombstone | Revokes active grants and scrubs mutable linkage while preserving WORM legal proof. | `EV_PnC_Consent_registry` |
| `RC-RGT-003` | Rectification & Restriction Workflow | Processing restriction halts outbound token sync and roaming authorization. | `EV_PnC_Consent_registry` |
| `RC-RGT-004` | Rights SLA Tracking | Tracks statutory 30-day KVKK response deadline on every rights ticket. | `EV_PnC_Consent_registry` |
| `RC-REV-001` | One-Step Instant Revocation | Revoking a grant is at least as simple as granting and takes immediate local effect. | `EV_PnC_Consent_registry` |
| `RC-REV-002` | Dual Topic Outbox Publication | Publishes compacted `ev.consent.grant-changed.v1` (key=`grantId`) and append-only `ev.consent.grant-event-logged.v1`. | `EV_PnC_Consent_registry` |
| `RC-REV-003` | Downstream Hub Token Invalidation <= 15m | Propagation workers invalidate pushed tokens at CPOs/hubs within 15 minutes. | `EV_PnC_Consent_testkit` |
| `RC-REV-004` | Retry & Dead-Letter Escalation | Failed downstream revocations retry with backoff and alert via DLT before SLA breach. | `EV_PnC_Consent_registry` |
| `RC-GATE-001` | Selective Token Push Gate | Unconsented drivers' RFID/EMAID tokens are never pushed to CPOs or roaming hubs. | `EV_PNC_ocpi-emsp` |
| `RC-GATE-002` | Fail-Closed Roaming PDP | `EV_PnC_Consent_decision` returns `DENY` on missing, expired, revoked, or errored lookups. | `EV_PnC_Consent_decision` |
| `RC-GATE-003` | Category Subset Enforcement | Requested data categories must be a strict subset of the grant's `allowedCategories`. | `EV_PnC_Consent_decision` |
| `RC-GATE-004` | Contract & Grant Co-Gating | Both active PnC contract/token and active roaming consent are required for `ALLOWED`. | `EV_PNC_ocpi-emsp` |
| `RC-NFR-001` | PDP Latency & Throughput Budget | `p95 <= 50 ms` at `2,000 decisions/s` (2x target load) with async `ev.consent.decision-logged.v1` audit. | `EV_PnC_Consent_decision` |
| `RC-NFR-002` | Türkiye Data Residency & Dual-DC DR | Active + warm-standby Türkiye data centres with `RPO <= 5 min` and `RTO <= 1 h`. | `EV_PnC_Consent_infra` |
