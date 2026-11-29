# ADR-0002: CQRS Fail-Closed Roaming PDP

- **Status:** Accepted
- **Decision:** Deploy `EV_PnC_Consent_decision` as stateless Java 26 + Spring Boot 4 PDP with L1/Redis read model defaulting to `DENY` on any error.
