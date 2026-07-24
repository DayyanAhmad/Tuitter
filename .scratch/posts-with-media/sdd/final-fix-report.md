# Posts-with-Media — final spec review fixes

**Date:** 2026-07-24  
**Branch:** main (local, not pushed)

## Findings addressed

### 1. Narrow stacked loading/failed reserve thumb box

**Problem:** Below 60 cols, narrow Timeline used `mediaLine`, which returned a one-line loading label and `""` on fetch error — no reserved ~24×8 box, so layout jumped when media arrived.

**Fix:**
- Added `stackedTimelineMediaBlock()` in `media_render.go` — delegates loading/failed to existing `mediaThumbBlock` / `reserveThumbBox`; ready state still uses kitty placeholders.
- `postView` narrow Timeline path now calls `stackedTimelineMediaBlock` instead of `mediaLine`. Detail and wide paths unchanged.

**Tests:**
- Strengthened `TestNarrowTimelineLoadingMediaReservesHeight` — asserts ≥8 media rows between loading label and engagement.
- Added `TestNarrowTimelineFailedMediaReservesThumbBox` — asserts `[image failed]` label inside reserved ≥8-row box.

### 2. Wrap-under width vs indent

**Problem:** `timelineMediaCard` re-wrapped overflow at full terminal width, then `indentLines("  ", card)` added 2 cols — under-thumb lines could exceed terminal width by 2.

**Fix:** Wrap under-thumb overflow at `width - 2` (matching effective budget of `postBody`'s `Width + PaddingLeft(2)`), in both `timelineMediaCard` and `timelineMediaCardLineCount`.

**Tests:**
- Added `TestWideTimelineWrapUnderRespectsIndent` — under-thumb lines with `underwrap` token must not exceed terminal width.

## Unchanged (per scope)

- Detail layout
- +N formula
- Wide side-by-side structure
- Threshold 60 cols

## Verification

```
go test ./...
ok  github.com/local/xeeting/internal/ui  0.022s
(all packages pass)
```

## Commit

`84f5c65` — `fix(ui): narrow media reserve box and wrap-under indent`
