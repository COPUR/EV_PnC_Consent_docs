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

## Verification
```bash
go vet ./... && go test -race -v ./...
go run ./cmd/consent-docs-check
```

Apache-2.0.
