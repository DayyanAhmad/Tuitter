# Task 02 — Empty, error, expiry, and stale safety

**What to build:** Replies section handles empty threads, fetch failures, Session expiry (401/403 hard-stop like Timeline), and ignores stale reply results if the user left Detail or opened another Post before the fetch finished.

**Blocked by:** 01 (done)

## Acceptance

- [ ] Empty replies section when there are no replies (no endless spinner)
- [ ] Error state when replies fetch fails (non-auth)
- [ ] Session expiry on replies fetch hard-stops the Reader like Timeline
- [ ] Stale reply results ignored after Esc / re-Enter on a different Post
- [ ] Tests cover empty, error, expiry, and stale generation

## Spec notes

Use `xclient.ErrSessionExpired` path. Generation stamp already started in Task 01 — harden it.
TDD. Commit on main. Report → `.scratch/detail-replies/sdd/task-02-report.md`
