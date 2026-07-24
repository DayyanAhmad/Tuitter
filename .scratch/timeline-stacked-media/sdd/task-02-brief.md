# Task 02 Brief — Keep +N and loading reserve on stacked Timeline

**Feature:** Timeline stacked Media (text above, image below)  
**Ticket:** `.scratch/timeline-stacked-media/issues/02-plus-n-and-loading-reserve.md`  
**Design:** `docs/superpowers/specs/2026-07-24-timeline-stacked-media-design.md`  
**Depends on:** Task 01 (done — always-stacked Timeline Media)

## What to build

On the always-stacked Timeline path (including wide terminals), multi-image Media Posts still show a clear `+N` hint for extras beyond the first image, and loading/failed Media still reserves the full ~24×8 thumb box so card height does not jump when the image arrives. Timeline still shows only the first image; Detail carousel stays as today.

## Acceptance criteria

- [ ] Single-image Media Posts show no `+N` hint
- [ ] Multi-image Media Posts show `+N` where N is the count of images beyond the first
- [ ] Loading/failed Media reserves the thumb box height on stacked Timeline (wide and narrow)
- [ ] Timeline still renders only the first image
- [ ] Detail still cycles all images with existing keys

## Test seam (confirmed)

Reader UI model rendered `View` / post layout and height budgeting — same family as existing `layout_media`, `wrap`, `media_indent`, `viewport` tests.

## TDD required

Red → green at that seam. Prefer asserting observable `+N` / reserved-row behavior on **wide** stacked Timeline (the regression risk after Task 01), not internal helper names. Reuse/extend existing +N and loading-reserve tests if they already cover stacked; add wide-width coverage where missing.

## Implementation notes

- Task 01 already routes all Timeline widths through stacked media. This task verifies and, if needed, fixes `+N` overlay + loading/failed reserve on that path.
- Thumb box remains ~24×8; first image only on Timeline (ADR 0006).
- Do not reintroduce side-by-side.
- Domain vocabulary: Timeline, Post, Media, Focus, Detail, Reader.

## Out of scope

- Re-layout / side-by-side
- OSC 8, avatars, video, Detail replies changes
