# ADR-0003: WORM Signed Receipts & <=15m Revocation SLA

- **Status:** Accepted
- **Decision:** Publish compacted `grant-changed` + append-only `grant-event-logged`, archive >=395d in WORM, and enforce `<= 15m` hub token invalidation.
