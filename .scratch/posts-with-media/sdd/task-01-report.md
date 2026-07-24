# Task 01 Report — Wide Timeline side-by-side card

**Status:** DONE  
**Branch:** main (not pushed)

## TDD evidence

### RED (tests before implementation)

```
go test ./internal/ui/ -run 'TestWideTimeline|TestTimelineThumb|TestLoadingMedia|TestDetailMedia' -count=1

--- FAIL: TestWideTimelineMediaPostSideBySideLayout
    thumb should not sit alone between body and engagement (stacked layout)

--- FAIL: TestTimelineThumbCellsCappedAt24x8
    timeline thumb = 36x9, want 24x8

--- FAIL: TestLoadingMediaReservesThumbBoxHeight
    loading should reserve thumb box (>=8 rows), got 2 card rows

PASS: TestWideTimelineTextOnlyPostStaysStacked
PASS: TestDetailMediaPostStaysStacked
```

### GREEN (after implementation)

```
go test ./internal/ui/ -run 'TestWideTimeline|TestTimelineThumb|TestLoadingMedia|TestDetailMedia|TestFocusedPlaceholders|TestVisibleMedia' -count=1
ok  	github.com/local/xeeting/internal/ui	0.010s

go test ./... -count=1
ok  	github.com/local/xeeting/internal/app	0.014s
ok  	github.com/local/xeeting/internal/kittyimg	0.004s
ok  	github.com/local/xeeting/internal/session	0.007s
ok  	github.com/local/xeeting/internal/ui	0.025s
ok  	github.com/local/xeeting/internal/xclient	0.014s
```

## What changed

### `internal/ui/model.go`
- `postView`: wide Timeline media Posts use side-by-side card (header → thumb+body rows → engagement).
- `estimatePostLines`: budgets `max(8 thumb rows, body lines beside thumb)` for wide media Posts.

### `internal/ui/media_render.go`
- Timeline `mediaCells()` capped at **24×8** (Detail unchanged).
- New helpers: `timelineWide()`, `timelineThumbCells()`, `timelineBodyWidth()`, `mediaThumbBlock()`, `reserveThumbBox()`, `joinSideBySide()`.
- Loading/failed states reserve full 8-row thumb box with label on row 0.

### `internal/ui/layout_media_test.go`
- Replaced obsolete `TestPostViewPutsMediaBetweenTextAndEngagement` with five focused tests covering side-by-side layout, text-only stacked, 24×8 cap, loading reserve, and Detail unchanged.

## Acceptance criteria

| Criterion | Met |
| --- | --- |
| Wide Timeline Media Post: header above side-by-side thumb + body | ✅ |
| Thumb capped ~24×8 fit/letterbox | ✅ |
| Engagement under full card | ✅ |
| Text-only Posts stacked (no empty left column) | ✅ |
| Loading/failed reserves thumb box height | ✅ |
| Detail layout and keys unchanged | ✅ |

## Out of scope (deferred)

- Long text wrap-under (Task 02)
- Multi-image `+N` (Task 03)
- Narrow stacked fallback (Task 04)

## Self-review

**Strengths**
- Minimal seam change at `postView` / `mediaCells`; Detail path untouched.
- Loading reserve prevents layout jump when image arrives.
- Tests assert layout structure, not implementation details.

**Concerns / follow-ups**
- Body taller than 8 rows extends only in the right column (wrap-under is Task 02).
- Failed media shows `[image failed]` label in reserved box; no retry UI.
- Wide threshold (≥60 cols) is constant-only; narrow fallback deferred to Task 04.

## Commit

```
feat(ui): wide Timeline side-by-side media card
```

Files: `internal/ui/model.go`, `internal/ui/media_render.go`, `internal/ui/layout_media_test.go`
