# 02 — Empty, error, expiry, and stale safety

**What to build:** Replies section handles empty threads, fetch failures, Session expiry (401/403 hard-stop like Timeline), and ignores stale reply results if the user left Detail or opened another Post before the fetch finished.

**Blocked by:** 01 — First-page replies under Detail

**Status:** done

- [x] Empty replies section when there are no replies (no endless spinner)
- [x] Error state when replies fetch fails (non-auth)
- [x] Session expiry on replies fetch hard-stops the Reader like Timeline
- [x] Stale reply results are ignored after Esc / re-Enter on a different Post
- [x] Tests cover empty, error, expiry, and stale generation
