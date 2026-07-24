# Task 01 Report — Always-stack Timeline Media

**Status:** DONE  
**Branch:** `feat/timeline-stacked-media`  
**BASE:** `30143725a5ef0fd3368aa47c5e51c3a09517dbe3`

## What changed

Timeline Media Posts now always render as stacked cards (header → full-width body → ~24×8 thumb → engagement) at every terminal width.

### Production

- `internal/ui/model.go`
  - `postView`: removed wide side-by-side branch; Timeline always uses `stackedTimelineMediaBlock` under `postBody`.
  - `estimatePostLines`: removed beside/under card height estimate; packing uses header + wrapped body + reserved thumb rows + engagement.
- `internal/ui/media_render.go`
  - Removed `timelineWideMinWidth`, `timelineWide()`, `timelineBodyWidth()`, `joinSideBySide()`, `timelineMediaCard()`, `timelineMediaCardLineCount()`.
  - Kept `stackedTimelineMediaBlock`, thumb cells (~24×8), `+N` overlay helper, and loading/failed reserve via `mediaThumbBlock`.

### Tests

- Rewrote wide side-by-side / wrap-under / threshold / resize assertions to expect stacked order (body before thumb; no same-line pairing).
- Renamed Kitty FG regression to stacked Timeline wording (`placeholder_diag_test.go`).
- Left narrow stacked, text-only, Detail stacked, `+N`, and loading-reserve tests in place (ticket 02 owns deeper +N / reserve verification).

## Commits

| SHA | Message |
| --- | --- |
| `5bc113e8ee3bc1ec235b9d4307ad4b38da5bed56` | `feat(ui): always stack Timeline Media text above thumb` |

## TDD

1. **RED:** Replaced side-by-side expectations with stacked assertions. `TestWideTimelineMediaPostStackedLayout` (and siblings) failed because wide path still joined thumb beside body.
2. **GREEN:** Switched Timeline `postView` / packing to always-stack and deleted the side-by-side helpers.
3. Focused + full suite green.

## Test commands + results

```text
# RED (before implementation)
go test ./internal/ui/ -run 'TestWideTimelineMediaPostStackedLayout|TestWideTimelineLongBodyStaysAboveThumb|TestTimelineMediaPostStackedAtFormerWideThreshold|TestTimelineMediaStaysStackedOnResize' -count=1
# FAIL — wide still side-by-side

# GREEN (after implementation)
go test ./internal/ui/ -count=1
# ok

go test ./... -count=1
# ok (app, kittyimg, session, ui, xclient)
```

## Acceptance checklist

- [x] Wide Timeline Media Posts render body above the thumb (not side-by-side)
- [x] Narrow Timeline Media Posts remain stacked the same way
- [x] Engagement sits under the full card
- [x] Text-only Posts remain stacked (no empty media column)
- [x] Visible-range / packing height matches the stacked card (no beside/under split)
- [x] Detail view layout and keys remain unchanged

## Self-review

- **YAGNI:** Deleted unused wide layout helpers rather than leaving dead code; no new config/mode for side-by-side.
- **Domain vocabulary:** Timeline / Post / Media / Detail / Focus / Reader used in comments and tests.
- **Scope:** Did not change `+N` overlay logic or Detail carousel; ticket 02 owns verification focus for +N and loading reserve on the stacked path.
- **Seam:** Behavior asserted via `postView` / `View` / `visibleRange`, not helper names.

## Concerns

- Workspace branch was switched away from `feat/timeline-stacked-media` mid-session by an external process; commit was re-applied/confirmed on the correct branch afterward. No code impact beyond process friction.
- Loading reserve still relies on the existing `stackedTimelineMediaBlock` → `mediaThumbBlock` path (unchanged semantics); ticket 02 should still verify reserve behavior end-to-end on the unified stacked path.
