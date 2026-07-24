# Task 04 Report — Narrow terminal stacked fallback

**Status:** DONE  
**Branch:** main (not pushed)

## TDD evidence

### RED → GREEN

New tests added first. Implementation already existed from Task 01 (`postView` stacked path when `!timelineWide()`); all five tests passed on first run — no production changes required.

```
go test ./internal/ui/ -run 'TestNarrow|TestTimelineMediaPostSideBySideAtThreshold|TestTimelineMediaLayoutSwitchesOnResize' -count=1
ok  	github.com/local/xeeting/internal/ui

go test ./... -count=1
ok   (all packages)
```

## What changed

### `internal/ui/layout_media_test.go`
- `TestNarrowTimelineMediaPostStackedLayout`: width 59 → header → body → media → engagement, no same-line pairing.
- `TestTimelineMediaPostSideBySideAtThreshold`: width 60 → side-by-side still active.
- `TestTimelineMediaLayoutSwitchesOnResize`: `WindowSizeMsg` 59→80 switches stacked ↔ side-by-side.
- `TestNarrowTimelineLongBodyFullWidth`: no wrap-under gutter at narrow width.
- `TestNarrowTimelineLoadingMediaReservesHeight`: loading label after body at 59 cols.

### Production (verified, unchanged)
- `timelineWide()` gates at 60 cols (`media_render.go`).
- `postView` wide path: side-by-side + wrap-under + +N (Tasks 01–03).
- `postView` narrow path: stacked via `postBody` + `mediaLine` fallback.
- `WindowSizeMsg` updates `width`/`height` and `reloadMediaFresh()`.
- Detail always stacked (`modeDetail` skips wide path).

## Acceptance criteria

| Criterion | Met |
| --- | --- |
| Below ~60 cols, Media Posts stacked | ✅ |
| At/above 60, side-by-side applies | ✅ |
| Resize across threshold updates layout | ✅ |
| Detail stacked at all widths | ✅ (existing test) |

## Self-review

**Strengths**
- Threshold behavior fully regression-locked without duplicating wide-path tests.
- Resize test exercises real `Update(tea.WindowSizeMsg)` path.

**Concerns**
- Stacked narrow media still fetches at 24×8 thumb cells; acceptable for this slice but could feel oversized on very narrow terminals later.

## Commit

```
test(ui): narrow timeline stacked fallback at <60 cols
```

Files: `internal/ui/layout_media_test.go`
