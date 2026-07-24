# Posts with Media (Timeline side-by-side)

**Date:** 2026-07-24  
**Status:** superseded (Timeline layout) by [`2026-07-24-timeline-stacked-media-design.md`](./2026-07-24-timeline-stacked-media-design.md)  
**Product:** tuitter  
**Glossary:** [`CONTEXT.md`](../../../CONTEXT.md)

## Goal

On the Timeline, Posts that have photo Media render as an X-like card: **thumb on the left, body text on the right**, without avatars. Detail stays stacked for this slice.

## Non-goals (this slice)

- Avatars
- OSC 8 / clickable hyperlinks
- Detail replies / thread fetch (deferred follow-on; Detail remains Post + Media carousel)
- Video / GIF (unchanged: photos only)
- Changing Detail to side-by-side

## Layout (Timeline, media Posts)

```
┌──────────────────────────────────────────────┐
│ DisplayName  @handle              relative   │  ← full width above
├────────────┬─────────────────────────────────┤
│            │ body text wraps in right column │
│   thumb    │ …                               │
│  (fit box) │                                 │
│            ├─────────────────────────────────┤
│            │ (if body taller than thumb:)    │
├────────────┴─────────────────────────────────┤
│ …body continues full width under the thumb   │
├──────────────────────────────────────────────┤
│ ♥ count · replies · …                        │  ← under full card
└──────────────────────────────────────────────┘
```

### Rules (locked)

| Topic | Decision |
| --- | --- |
| Overflow text | Beside thumb first; **continue full-width under** when taller than the thumb |
| Thumb box | **Capped** max width + max height (~**24 cols × 8 rows**) |
| Scale mode | **Fit / letterbox** inside the box (full image visible; no crop) |
| Multi-image | First image only + **`+N`** hint (e.g. `+2` when 3 photos) |
| Engagement | Under the **full card**, not under one column |
| Identity | DisplayName / @handle **full-width above** the side-by-side block |
| Narrow terminal | Below a width threshold (~**60 cols**), **fallback to stacked** (image under text) |
| Loading / error | **Reserve** the full thumb box (dim/blank + short label) so layout does not jump when Media arrives |

### Text-only Posts

Unchanged stacked layout (no left column). Engagement still under the card for consistency.

### Detail

Unchanged for this slice: stacked header → body → larger Media; `n`/`p` carousel. Replies are a separate later design.

## Media plumbing

Reuse existing Kitty unicode-placeholder path (`internal/kittyimg`, `media_render`):

- Timeline still shows **first** image for each visible Post; prefetch ±N unchanged in spirit.
- Side-by-side Timeline uses the **compact** cell budget (~24×8); Detail keeps the larger `mediaCells()` Detail sizes.
- Placeholder rows must stay column-aligned with the left thumb (indent/pad consistent with today’s Focus indent tests).
- Soft Timeline reload keeps ready Media; ClearAll on resize / entering Detail (existing policy).

## Implementation sketch (not a plan)

Primary touch: `internal/ui` Post rendering / height budgeting (`postBody`, visible-range packing, media cell sizing). No GraphQL or domain model change required beyond optional display of `len(MediaURLs)-1` for `+N`.

## Success criteria

1. Media Posts on a wide Timeline read as side-by-side cards; long text does not stay forever in a narrow column.
2. Thumb size is stable while loading; packing height accounts for reserved box + wrap-under text.
3. Narrow panes fall back to stacked without unreadable 5-col text.
4. Detail behavior and keys unchanged; no reply UI in this slice.

## Follow-ons (explicitly deferred)

1. Detail replies / thread for the focused Post  
2. OSC 8 links in Post text  
3. Optional Detail side-by-side (only if Timeline cards prove the pattern)
