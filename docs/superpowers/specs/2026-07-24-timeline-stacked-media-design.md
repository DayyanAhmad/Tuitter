# Timeline stacked Media (text above, image below)

**Date:** 2026-07-24  
**Status:** approved (brainstorming) — pending implementation plan  
**Product:** tuitter  
**Glossary:** [`CONTEXT.md`](../../../CONTEXT.md)  
**Supersedes (Timeline layout only):** [`2026-07-24-posts-with-media-design.md`](./2026-07-24-posts-with-media-design.md)

## Goal

Return Timeline Media Posts to a stacked card: **body text full-width above, thumb below** — matching the feel of the older PATH `tuitter` build — while keeping the useful extras from the side-by-side slice (`+N`, stable loading reserve).

## Non-goals

- Avatars
- OSC 8 / clickable hyperlinks
- Changing Detail layout (stays stacked + carousel + existing replies behavior)
- Video / GIF (photos only, unchanged)
- Keeping side-by-side as an optional/config mode

## Layout (Timeline, media Posts)

```
┌──────────────────────────────────────────────┐
│ DisplayName  @handle              relative   │
├──────────────────────────────────────────────┤
│ body text wraps full width                   │
├──────────────────────────────────────────────┤
│              thumb (~24×8 fit box)           │
│              (+N overlay when multi-image)   │
├──────────────────────────────────────────────┤
│ Like count · Reply count                     │
└──────────────────────────────────────────────┘
```

Applies at **every** Timeline width. No thumb-left / text-right path; no wrap-under; no ~60-col layout switch for stacking vs side-by-side.

### Rules (locked)

| Topic | Decision |
| --- | --- |
| Order | Header → full-width body → thumb → engagement |
| Thumb box | Capped ~**24 cols × 8 rows**; fit / letterbox (no crop) |
| Multi-image | First image only + **`+N`** hint on the thumb |
| Loading / error | **Reserve** the same thumb box (label in-box) so height does not jump |
| Engagement | Under the full card |
| Narrow / wide | Same stacked layout; only wrap width changes with terminal cols |
| Text-only Posts | Unchanged stacked layout (no thumb) |

### Detail

Unchanged: stacked header → body → larger Media; `n`/`p` carousel; replies as already implemented.

## What to remove

- Wide Timeline side-by-side card (`timelineMediaCard` / `joinSideBySide` and callers)
- Wrap-under body beside/under the thumb
- `timelineWide()` branching that chooses side-by-side vs stacked for media layout

Height budgeting returns to: header + wrapped body lines + reserved thumb rows + engagement (no beside/under split).

## Media plumbing

Reuse existing Kitty unicode-placeholder path (`internal/kittyimg`, `media_render`):

- Timeline still shows **first** image per visible Post; prefetch ±N unchanged in spirit
- Compact Timeline cell budget (~24×8) for the reserved thumb; Detail keeps larger `mediaCells()` sizes
- Soft Timeline reload keeps ready Media; ClearAll on resize / entering Detail (existing policy)

## Success criteria

1. Wide and narrow Timeline Media Posts both read as text-above-image stacked cards.
2. Multi-image Posts still show `+N` on the thumb.
3. Loading/error states reserve the thumb box; packing height does not jump when Media arrives.
4. Detail behavior and keys unchanged.

## Follow-ons (explicitly deferred)

1. OSC 8 links in Post text  
2. Any future revisit of side-by-side (only if stacked proves insufficient again)
