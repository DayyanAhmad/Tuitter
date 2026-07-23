# 08 — Session expiry hard-stop

**What to build:** When X rejects the Session (refresh, Like, or initial load), xeeting hard-stops the “logged in” fiction: clear error and path back to Session store re-import — no silently stale Timeline.

**Blocked by:** 04 — Live Timeline in Reader.

**Status:** ready-for-agent

- [ ] Auth rejection on Timeline load or refresh triggers hard-stop + re-import path
- [ ] Auth rejection on Like triggers the same Session expiry handling
- [ ] User cannot continue browsing as if still authenticated after expiry
- [ ] Message explains that Session cookies must be re-imported
