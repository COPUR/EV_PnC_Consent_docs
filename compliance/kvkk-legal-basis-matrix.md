# KVKK Legal-Basis & Cross-Border Safeguard Matrix

| Purpose Key | Data Categories | KVKK Art. 5 Basis | Cross-Border Art. 9 Safeguard | Retention |
|---|---|---|---|---|
| `roaming.authorize` | `TOKEN_UID`, `EMAID` | Explicit consent / Contract | SCC + active `RC-SFG-001` | Grant lifetime + 30d decision log |
| `roaming.token_sync` | `TOKEN_UID`, `EMAID` | Explicit consent (`RC-GATE-001`) | Active hub safeguard (`DE`/`FR`/`NL`) | Revoked <=15m |
| `roaming.cdr_settlement` | `CDR_BILLING` | Legal obligation & Contract | Minimized billing fields | WORM >=395d |
| `pnc.contract_provisioning` | `EMAID` | Contract + MO PKI consent | Hubject/GIREVE PKI safeguard | Cert validity |
| `analytics.pseudonymous` | `PSEUDONYMOUS_TRIP` | Legitimate interest (H3 res-8) | Türkiye residency | 2 seasons |
| `loyalty.profiling` | `CDR_BILLING`, `PSEUDONYMOUS_TRIP` | Optional opt-in (`RC-GRT-002`) | Türkiye residency | Until opt-out |

## Governance Sign-Off (`TR-05`)

See [tr-05-governance-signoff-record.md](tr-05-governance-signoff-record.md) for the Provisional Engineering Sign-Off on `RC-SFG-001..003` fail-closed cross-border enforcement and the pre-production DPO / KVKK Board SCC filing gate.
