# Task 02 Report — Keep +N and loading reserve on stacked Timeline

**Status:** DONE  
**Branch:** `feat/timeline-stacked-media`  
**BASE:** `5bc113e8ee3bc1ec235b9d4307ad4b38da5bed56`

## What changed

Verified that after Task 01’s always-stacked Timeline Media path, `+N` and the ~24×8 loading/failed thumb reserve still behave correctly at wide widths (the former side-by-side path). Production already met the acceptance criteria; this task locked the behavior with stronger `postView` / `mediaTargets` assertions.

### Production

- No production code changes required.
- Stacked path already applies `mediaExtraHint` + `overlayThumbHint` on Timeline thumbs and reserves via `stackedTimelineMediaBlock` → `mediaThumbBlock` / `reserveThumbBox`.
- Timeline `mediaTargets` still loads only `MediaURLs[0]`; Detail carousel (`n`/`p`) unchanged (`TestDetailNPCyclesMediaWrapping`).

### Tests (`internal/ui/layout_media_test.go`)

- Strengthened `TestLoadingMediaReservesThumbBoxHeight` (width 80): assert body-before-reserve and `mediaRows >= 8` between loading label and engagement (same seam as narrow).
- Added `TestWideTimelineLoadingMultiImageShowsExtraHint`: loading + `+3` + ≥8 reserved rows at width 80.
- Added `TestWideTimelineFailedMediaReservesThumbBox`: failed label + ≥8 reserved rows at width 80.
- Added `TestWideTimelineRendersOnlyFirstImage`: single thumb block, `+2`, and `mediaTargets` first-URL-only.
- Existing wide single/multi `+N`, narrow reserve, Detail no-`+N`, and Detail `n`/`p` tests retained.

## Commits

| SHA | Message |
| --- | --- |
| `8c35150078828fb3ea42bee12487a3b2ec251b7d` | `test(ui): lock +N and thumb reserve on stacked Timeline` |

## TDD

1. **RED (probe):** Temporarily stripped Timeline `+N` overlay in `postView`. New/existing wide multi-image tests failed for missing `+N` / `+3` on loading reserve.
2. **GREEN:** Restored overlay (production already correct). Strengthened/new tests pass.
3. One early failure in `TestWideTimelineLoadingMultiImageShowsExtraHint` was test setup (missing `fetcher`); fixed setup — not a production bug.

## Test commands + results

```text
# Focused acceptance seam
go test ./internal/ui/ -run 'TestLoadingMediaReservesThumbBoxHeight|TestWideTimeline(Single|Multi|Loading|Failed|RendersOnly)|TestNarrowTimeline(Loading|Failed)|TestDetailMulti|TestDetailNP' -count=1
# ok

# Full suite before commit
go test ./... -count=1
# ok (app, kittyimg, session, ui, xclient)
```

## Acceptance checklist

- [x] Single-image Media Posts show no `+N` hint
- [x] Multi-image Media Posts show `+N` where N is the count of images beyond the first
- [x] Loading/failed Media reserves the thumb box height on stacked Timeline (wide and narrow)
- [x] Timeline still renders only the first image
- [x] Detail still cycles all images with existing keys

## Self-review

- **YAGNI:** No production edits; did not reintroduce side-by-side helpers.
- **Domain vocabulary:** Timeline / Post / Media / Detail used in test names and failure messages.
- **Scope:** Observable `postView` / `mediaTargets` / existing Detail key tests only; no helper-name coupling beyond existing patterns.
- **Seam:** Wide-width assertions are the regression risk after Task 01; narrow reserve tests kept as cross-check.

## Concerns

- Main workspace was switched mid-session to `feat/body-hyperlinks` with an unresolved `model.go` merge; Task 02 work ran in `.worktrees/timeline-stacked-media` on `feat/timeline-stacked-media`. Commit is on that branch. Parent may need to reconcile the main checkout separately.
