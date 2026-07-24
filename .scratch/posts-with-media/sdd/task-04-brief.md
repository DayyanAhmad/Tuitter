# Task 04 — Narrow terminal stacked fallback

**What to build:** Below ~60 terminal columns, Media Posts fall back to stacked layout (image under text) so the body is not crushed into a tiny column. Crossing the width threshold switches between side-by-side and stacked without breaking Detail.

**Blocked by:** 01 (done); Task 02 wrap-under should still apply only when wide side-by-side is active

**Status:** ready-for-agent

## Acceptance criteria

- [ ] Below ~60 cols, Media Posts render stacked (body then Media)
- [ ] At/above the wide threshold, side-by-side from Task 01 still applies
- [ ] Resizing across the threshold updates layout on the next render
- [ ] Detail remains stacked at all widths for this slice

## Exact values

- Threshold: **60** cols (`timelineWide` already gates at 60 from Task 01 — verify/complete stacked path below it)
- Stacked = header → full-width body → Media → engagement (pre–side-by-side shape)
- Loading reserve still applies in stacked path as today

## Test seam (TDD)

`internal/ui` View/postView with width 59 vs 60+.

## Out of scope

- Changing Detail to side-by-side
- Replies
