# Session cookies live in an encrypted Session store

v1 imports `auth_token` + `ct0` once, encrypts them on disk, and reuses them. Env-only is awkward day-to-day; live browser cookie scraping is convenient but brittle and invasive. Env overrides may still exist for power users, but the default path is the Session store.

**Status:** accepted

**Considered Options:** env vars only · browser cookie store scrape · encrypted local Session store
