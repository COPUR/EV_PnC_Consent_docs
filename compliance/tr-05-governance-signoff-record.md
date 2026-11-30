# `TR-05` Governance Record — KVKK Art. 9 Cross-Border Roaming Safeguards

- **Decision ID:** `TR-05`
- **Status:** **Provisional Engineering Sign-Off Recorded** (Runtime fail-closed enforcement active; external DPO & KVKK Board SCC filing tracked prior to production cross-border cutover)
- **Date:** `2026-11-30`
- **Scope:** Cross-border personal data transfers across European roaming hubs (`Hubject` — `DE`, `GIREVE` — `FR`, `e-clearing.net / ECHX` — `NL`) for `roaming.authorize`, `roaming.token_sync`, `roaming.cdr_settlement`, and `pnc.contract_provisioning`.

---

## 1. Runtime Technical Safeguards Verified (`RC-SFG-001..003`)

1. **Fail-Closed Roaming PDP (`EV_PnC_Consent_decision`):**
   - Any authorization or selective OCPI token push targeting a destination country outside `TR` is **denied (`DENY`, `MISSING_CROSS_BORDER_SAFEGUARD`)** unless an active, unrevoked, non-expired `CrossBorderSafeguard` record (`SCC_KVKK_2024`, `BINDING_CORPORATE_RULES`, or `ADEQUACY_DECISION`) is present for `(hubId, destinationCountry)` AND the driver's explicit grant covers the requested purpose (`RC-SFG-001`, `RC-SFG-002`).
2. **Data Minimization & Pseudonymization (`EV_PNC_ocpi-emsp`, `EV_PNC_hub-gateway`):**
   - Only minimal roaming identifiers (`TOKEN_UID`, `EMAID`, session/CDR settlement fields) traverse hub links; national identity numbers, raw payment card numbers, and unhashed driver profiles never leave Türkiye (`RC-SFG-003`, [kvkk-legal-basis-matrix.md](kvkk-legal-basis-matrix.md)).
3. **Revocation Propagation SLA (`<= 15 min`):**
   - Revoking consent or expiring a cross-border safeguard immediately invalidates the CQRS PDP cache and triggers selective token withdrawal (`RC-REV-001..003`), verified end-to-end in `EV_PnC_Consent_testkit`.
4. **Immutable Audit Trail (`ADR-0003`):**
   - Every cross-border allow/deny decision emits `consent.decision-logged.v1` and anchors signed receipts in Türkiye-resident 400-day `COMPLIANCE` WORM storage (`EV_PnC_Consent_infra`).

---

## 2. Governance Gate Before Live Cross-Border Traffic

| Gate Item | Owner | Status | Enforcement |
|---|---|---|---|
| Runtime `RC-SFG-001..003` fail-closed PDP & conformance suite (`31/31` `RC-*`) | Platform & Application Architecture | **APPROVED (`2026-11-30`)** | Enforced in `EV_PnC_Consent_decision` + `EV_PnC_Consent_testkit` |
| External DPO Legal Opinion & KVKK Art. 9 Standard Contractual Clauses (SCC) Board Notification (`Hubject GmbH`, `GIREVE SAS`, `Smartlab / e-clearing.net`) | External Legal Counsel / DPO | **PENDING FILING (Pre-Prod Gate)** | Cross-border hub safeguard records remain disabled (`ACTIVE=false`) in `prod` until filing reference numbers are registered |
