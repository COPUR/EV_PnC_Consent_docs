# EV_PnC_Consent_docs

Architecture, ADRs (`0001`–`0003`, [0007: Consent Layers and the ConsentSource Boundary](adr/0007-consent-layers-and-consentsource-boundary.md)), 31-requirement `RC-*` specification ([roaming-consent-spec.md](specs/roaming-consent-spec.md)), KVKK Art. 5/9 legal-basis matrix ([kvkk-legal-basis-matrix.md](compliance/kvkk-legal-basis-matrix.md)), `TR-05` cross-border governance sign-off record ([tr-05-governance-signoff-record.md](compliance/tr-05-governance-signoff-record.md)), STRIDE threat model ([stride-threat-model.md](security/stride-threat-model.md)), AWS Well-Architected review ([well-architected-review.md](architecture/well-architected-review.md)), and PlantUML diagrams.

Services in the Consent family align with `ADR-0012 rev 0.4` (**Java 26 + Spring Boot 4.1.2**, zero Kotlin) and `ADR-0010` (**Apache Avro** `BACKWARD_TRANSITIVE` schemas in `EV_PnC_Consent_contracts`).

## Architecture Diagrams

### Container Architecture

![EV_PnC_Consent Container Architecture](architecture/diagrams/consent-c4-containers.svg)

Source: [consent-c4-containers.puml](architecture/diagrams/consent-c4-containers.puml)

### Revocation Propagation SLA (`<= 15m`, `RC-REV-003`)

![Revocation Propagation Sequence](architecture/diagrams/revocation-sequence.svg)

Source: [revocation-sequence.puml](architecture/diagrams/revocation-sequence.puml)

## How to Run

```bash
go run ./cmd/consent-docs-check
```

## How to Test

```bash
go vet ./... && go test -race -v ./...
gitleaks detect --source . --verbose
```

## Ownership

Owning squad: **CON Consent** (`consent-agent`, Kaneo board `CON`, MCP port `7102`) · Visibility: public · Wave 1.

## DORA Baseline

- First merged PR: `#2` (`2026-10-27T20:44:09Z`, `Add CI auditor workflow and .gitleaks.toml`)
- Latest merged PR recorded at baseline: `#8` (`2026-12-15T05:49:24Z`)
- Merged PR count: `4` over `48.38` days (`0.58` merges/week; first PR lead time `34.12h`, median lead time `23.40h`)

Apache-2.0.
