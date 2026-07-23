# 04 — Live Timeline in Reader

**What to build:** With a valid Session, the Reader loads the real home Timeline into the spacious UI, supports refresh, and keeps the last good Timeline on a transient network blip.

**Blocked by:** 01 — Static Reader chrome; 02 — Session store + import; 03 — X client: home Timeline.

**Status:** ready-for-agent

- [ ] Valid Session → Reader shows live home Timeline Posts (not fixtures)
- [ ] Refresh reloads Timeline on demand
- [ ] Network failure on refresh preserves last good Timeline and shows a non-blocking error
- [ ] Missing Session routes the user into import rather than a fake logged-in Timeline
