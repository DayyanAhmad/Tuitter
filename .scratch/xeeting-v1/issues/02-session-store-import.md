# 02 — Session store + import

**What to build:** A first-time user can paste `auth_token` and `ct0` into an encrypted Session store and reuse them on later launches (optional env override for power users). Secrets never need to live in the shell profile permanently.

**Blocked by:** None — can start immediately.

**Status:** ready-for-agent

- [ ] User can import Session cookies once and persist them encrypted with restricted permissions
- [ ] Subsequent launch loads Session from the Session store without re-paste
- [ ] Optional env override supplies Session when set
- [ ] Crypto round-trip tests pass; corrupted store fails closed
