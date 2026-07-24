# Task 02 Review — Keep +N and loading reserve on stacked Timeline

**Base:** `5bc113e8ee3bc1ec235b9d4307ad4b38da5bed56`  
**Head:** `8c35150078828fb3ea42bee12487a3b2ec251b7d`  
**Diff package:** `.scratch/timeline-stacked-media/sdd/task-02-review-pkg.md` (missing on disk; reviewed via `git diff` base..head)  
**Commit:** `8c35150` — `test(ui): lock +N and thumb reserve on stacked Timeline`  
**Scope:** `internal/ui/layout_media_test.go` only (+128 / −4); no production edits

### Spec Compliance

- ✅ Spec compliant
- Production already satisfied acceptance after Task 01; this task locks the regression surface at the requested Reader `postView` / `mediaTargets` seam with wide-width coverage.

Acceptance mapping (from diff + retained suite referenced by report):

| Criterion | Evidence |
| --- | --- |
| Single-image no `+N` | Retained `TestWideTimelineSingleImageNoExtraHint` (width 80, forbids `+` in view). |
| Multi-image `+N` (N = extras) | Retained `TestWideTimelineMultiImageShowsExtraHint` (`+2`); new `TestWideTimelineLoadingMultiImageShowsExtraHint` (`+3` while loading). |
| Loading/failed reserve ~8 rows, wide + narrow | Strengthened `TestLoadingMediaReservesThumbBoxHeight` (w=80: body-before-reserve + `mediaRows >= 8`); new `TestWideTimelineFailedMediaReservesThumbBox`; narrow `TestNarrowTimelineLoadingMediaReservesHeight` / `TestNarrowTimelineFailedMediaReservesThumbBox` retained. |
| Timeline first image only | New `TestWideTimelineRendersOnlyFirstImage`: one thumb placeholder, `+2`, `mediaTargets` length 1 / URL index 0. |
| Detail carousel keys unchanged | No production change; retained `TestDetailNPCyclesMediaWrapping` + `TestDetailMultiImageNoExtraHint` (outside this hunk, still in suite). |
| No side-by-side reintroduction | Tests-only; stacked order asserts on loading/failed wide path. |
| TDD / seam | Probe RED (temp strip Timeline overlay) then restore; committed asserts are observable `postView` / `mediaTargets`, not helper names. |

No missing requirements, no scope creep, no wrong-problem implementation. Tests-only deliverable matches the brief’s “verify and, if needed, fix” posture when production already meets criteria.

### Strengths

- Targets the real Task 01 regression risk: wide stacked path (former side-by-side) for `+N` and reserve.
- Loading multi-image case locks both hint and height together.
- Reserve measurement tightened from whole-card row count to loading/failed label → engagement span (matches narrow tests).
- Domain vocabulary in test names and failure messages (Timeline / Post / Media / Detail).

### Issues

#### Critical (Must Fix)

None.

#### Important (Should Fix)

None.

#### Minor (Nice to Have)

1. **`TestLoadingMediaReservesThumbBoxHeight` naming** — Uses width 80 and “wide stacked” failure text but keeps the generic name; renaming to `TestWideTimeline…` would match the new Wide* suite.
2. **Duplicated reserve index scan** — The load/fail → engagement row loop is copy-pasted across several tests; a tiny local helper would reduce noise (optional; file already uses this pattern).
3. **~24 col width not asserted** — Height (`>= 8`) is locked; thumb col budget (~24) remains implicit via `timelineThumbMaxCols`. Pre-existing gap; not required to fail this gate.
4. **Review-pkg absent** — Diff was recovered from git; controller may want to regenerate `task-02-review-pkg.md` for the archive.

### Assessment

**Spec:** APPROVED  
**Quality:** APPROVED  

**Reasoning:** Acceptance criteria are covered at the specified seam with emphasis on wide stacked Timeline. Production correctly already applied `mediaExtraHint` / `overlayThumbHint` and `stackedTimelineMediaBlock` → `reserveThumbBox`; the commit’s job was to lock that behavior, and the new/strengthened tests do so without scope creep or side-by-side return.
