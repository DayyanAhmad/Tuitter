# Task 01 — Wide Timeline side-by-side card

**What to build:** On a wide terminal, a Media Post shows DisplayName/@handle full-width above; a compact fit/letterbox thumb (~24×8) on the left; short body text on the right; engagement under the full card. Text-only Posts stay stacked. While Media is loading or failed, the left column still reserves the full thumb box so layout height does not jump when the image arrives.

**Blocked by:** None — can start immediately.

**Status:** ready-for-agent

## Acceptance criteria

- [ ] Wide Timeline Media Post renders header above a side-by-side thumb + body block
- [ ] Thumb uses capped ~24×8 fit/letterbox (not Detail’s larger size)
- [ ] Engagement sits under the full card, not under one column
- [ ] Text-only Posts remain stacked (no empty left column)
- [ ] Loading/failed Media reserves the thumb box height
- [ ] Detail view layout and keys remain unchanged

## Exact values (from design)

- Timeline thumb max box: ~**24 cols × 8 rows**
- Scale: **fit / letterbox** (no crop)
- Wide terminal assumed for this ticket (narrow fallback is Task 04 — do not implement stacked fallback here; assume width ≥ 60)
- No avatars, no OSC 8, no Detail side-by-side, no replies

## Test seam (TDD required)

Reader UI model: `postView` / `View` behavior tests in `internal/ui` (same family as `layout_media_test.go`, `wrap_test.go`, `media_indent_test.go`).

Update or replace `TestPostViewPutsMediaBetweenTextAndEngagement` — stacked text→media→engagement is no longer correct for wide Timeline Media Posts.

## Out of scope for this task

- Long text wrap-under (Task 02)
- Multi-image `+N` (Task 03)
- Narrow stacked fallback (Task 04)
