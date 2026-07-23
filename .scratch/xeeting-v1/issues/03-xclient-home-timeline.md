# 03 — X client: home Timeline

**What to build:** The X client port loads a home Timeline into domain Posts (including first Media URL, Post URL, liked state, counts) behind an injectable HTTP transport, with fixture tests and a distinct Session expiry error on auth failure.

**Blocked by:** None — can start immediately.

**Status:** done

- [x] `LoadHomeTimeline` maps recorded GraphQL fixtures to domain Posts with required v1 fields
- [x] First image URL and Post URL are populated when present in the fixture
- [x] Auth-failure responses surface as Session expiry (not a generic network error)
- [x] Tests use fixtures + HTTP double only — no live X required for CI
