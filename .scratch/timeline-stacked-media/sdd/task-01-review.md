# Task 01 Review — Always-stack Timeline Media

**Base:** `30143725a5ef0fd3368aa47c5e51c3a09517dbe3`  
**Head:** `5bc113e8ee3bc1ec235b9d4307ad4b38da5bed56`  
**Diff package:** `.scratch/timeline-stacked-media/sdd/task-01-review-pkg.md`

### Spec Compliance

- ✅ Spec compliant
- ⚠️ Cannot verify from diff: Detail **keys** (n/p carousel, etc.) — layout path for Detail is untouched (`mediaLine` branch remains); key handlers live outside this diff. Controller can treat as deferred whole-branch check if desired. Loading-reserve / `+N` end-to-end on the unified stacked path is explicitly ticket 02.

Acceptance mapping (from diff):

| Criterion | Evidence |
| --- | --- |
| Wide body above thumb | `postView` drops wide `timelineMediaCard` branch; always `stackedTimelineMediaBlock` on Timeline (`model.go`). Tests: `TestWideTimelineMediaPostStackedLayout`, `TestWideTimelineLongBodyStaysAboveThumb`. |
| Narrow same stack | Same Timeline branch for all widths; `TestNarrowTimelineMediaPostStackedLayout` retained. |
| Engagement under full card | `view += "\n  " + engagement` after body+media (`model.go`); order asserts `text → media → Like`. |
| Text-only stacked | Unchanged non-media path; `TestWideTimelineTextOnlyPostStaysStacked` retained. |
| Packing matches stacked | Wide-only `timelineMediaCardLineCount` branch removed from `estimatePostLines`; `TestVisibleRangeBudgetsStackedMediaLines`. |
| Detail unchanged | Timeline-only condition; Detail still uses `mediaLine`; `TestDetailMediaPostStaysStacked` retained. |
| No ticket-02 expansion | `overlayThumbHint` / `mediaThumbBlock` / `+N` helpers not rewritten; existing reserve/`+N` tests left in place. |
| TDD / seam | Side-by-side assertions inverted to stacked order via `postView`/`View`/`visibleRange`; no helper-name asserts. |

No missing requirements, no scope creep, no wrong-problem implementation.

### Strengths

- Clean deletion of the side-by-side surface (`timelineWide`, `timelineBodyWidth`, `joinSideBySide`, `timelineMediaCard`, `timelineMediaCardLineCount`) — production and packing share one stacked model.
- Tests rewrite the former wide/wrap-under/threshold/resize cases to demand stacked order and forbid same-line body+thumb pairing; packing test renamed to stacked budgeting.
- Domain language (Timeline / Post / Media / Focus / Detail) used in comments and failure messages.
- Kitty FG regression kept and reworded for stacked Timeline (`placeholder_diag_test.go`).

### Issues

#### Critical (Must Fix)

None.

#### Important (Should Fix)

None.

#### Minor (Nice to Have)

1. **`layout_media_test.go` — hardcoded former threshold `60`**  
   After deleting `timelineWideMinWidth`, `TestTimelineMediaPostStackedAtFormerWideThreshold` uses literal `60`. Fine as a historical regression marker; a local named const (e.g. `formerTimelineWideMinWidth = 60`) would document intent if that threshold is revisited.

2. **Named risk checked (not a finding):** Wide Timeline previously always called `mediaThumbBlock` (empty box even when not loading). Unified path uses `stackedTimelineMediaBlock`, which reserves only on loading/error (same as former narrow). Matches design (“Loading / error reserve”) and brief (ticket 02 owns deeper reserve verification). Confirmed by reading `mediaThumbBlock` / `stackedTimelineMediaBlock` beyond the truncated hunk.

### Assessment

**Spec:** APPROVED  
**Task quality:** Approved  

**Reasoning:** Diff implements always-stack Timeline Media with matching height budgeting, removes the wide layout switch, leaves Detail and +N/reserve plumbing alone, and backs the change with behavior-level tests at the requested Reader UI seam.
