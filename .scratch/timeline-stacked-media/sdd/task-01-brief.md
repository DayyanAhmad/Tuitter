# Task 01 Brief — Always-stack Timeline Media

**Feature:** Timeline stacked Media (text above, image below)  
**Ticket:** `.scratch/timeline-stacked-media/issues/01-always-stack-timeline-media.md`  
**Design:** `docs/superpowers/specs/2026-07-24-timeline-stacked-media-design.md`  
**Parent spec:** `.scratch/timeline-stacked-media/spec.md`

## What to build

At every Timeline width, a Media Post shows DisplayName/@handle, then full-width body text, then a compact fit/letterbox thumb (~24×8) under the text, then engagement under the full card. Wide terminals no longer put the thumb beside the body; wrap-under and the wide/narrow layout switch for stacking vs side-by-side are gone. Text-only Posts stay stacked. Detail layout and keys stay unchanged. Height packing matches the stacked card so neighbors still fill the terminal.

## Acceptance criteria

- [ ] Wide Timeline Media Posts render body above the thumb (not side-by-side)
- [ ] Narrow Timeline Media Posts remain stacked the same way
- [ ] Engagement sits under the full card
- [ ] Text-only Posts remain stacked (no empty media column)
- [ ] Visible-range / packing height matches the stacked card (no beside/under split)
- [ ] Detail view layout and keys remain unchanged

## Test seam (confirmed)

Reader UI model rendered `View` / post layout and height budgeting — same family as existing `layout_media`, `wrap`, `media_indent`, `viewport` tests.

## TDD required

Red → green at that seam. Prefer rewriting/replacing side-by-side assertions so wide terminals expect stacked order (body text appears before thumb rows). Do not assert internal helper names.

## Implementation notes

- Drop side-by-side card path (`timelineMediaCard` / `joinSideBySide` and wide-only branching in `postView` / line estimates).
- Always use the stacked Timeline media block (already used for narrow) at all widths.
- Keep thumb ~24×8 and existing Kitty path; do **not** change `+N` or loading-reserve behavior in this task (ticket 02 covers verifying those on the stacked path).
- Domain vocabulary: Timeline, Post, Media, Focus, Detail, Reader (see `CONTEXT.md`).
- ADRs: 0006 first-image-only, 0007 spacious layout, 0011 Kitty placeholders, 0012 Detail carousel.

## Out of scope for this task

- `+N` hint changes (ticket 02)
- Loading-reserve verification focus (ticket 02) — but don't break existing reserve behavior
- Detail replies / OSC 8 / avatars / video
