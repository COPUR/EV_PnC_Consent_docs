# EV_PnC_Consent_docs

Architecture, ADRs (`0001`–`0003`), 31-requirement `RC-*` specification ([roaming-consent-spec.md](specs/roaming-consent-spec.md)), KVKK Art. 5/9 legal-basis matrix ([kvkk-legal-basis-matrix.md](compliance/kvkk-legal-basis-matrix.md)), `TR-05` cross-border governance sign-off record ([tr-05-governance-signoff-record.md](compliance/tr-05-governance-signoff-record.md)), STRIDE threat model ([stride-threat-model.md](security/stride-threat-model.md)), AWS Well-Architected review ([well-architected-review.md](architecture/well-architected-review.md)), and PlantUML diagrams.

## Verification
```bash
PYTHONDONTWRITEBYTECODE=1 python3 tools/validate_docs.py
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s tests -v
```

Apache-2.0.
