# Task 02 Report — Long text continues under the thumb

**Status:** DONE  
**Branch:** main (not pushed)

## TDD evidence

### RED (tests before implementation)

```
go test ./internal/ui/ -run 'TestWideTimelineLongBody|TestVisibleRangeBudgetsWrapUnder' -count=1

--- FAIL: TestWideTimelineLongBodyWrapsUnderThumb
    want 8 side-by-side rows beside thumb, got 1
    (all body lines stayed in narrow right column)

--- FAIL: TestVisibleRangeBudgetsWrapUnderLines
    want neighbors around long Focus Media Post
    (long body not budgeted; neighbors missing)
```

### GREEN (after implementation)

```
go test ./internal/ui/ -run 'TestWideTimelineLongBody|TestVisibleRangeBudgetsWrapUnder|TestWideTimeline' -count=1
ok  	github.com/local/xeeting/internal/ui	0.010s

go test ./... -count=1
ok  	github.com/local/xeeting/internal/app	0.013s
ok  	github.com/local/xeeting/internal/kittyimg	0.003s
ok  	github.com/local/xeeting/internal/session	0.006s
ok  	github.com/local/xeeting/internal/ui	0.019s
ok  	github.com/local/xeeting/internal/xclient	0.015s
```

## What changed

### `internal/ui/media_render.go`
- `timelineMediaCard`: splits body at narrow width, places first 8 lines beside thumb via `joinSideBySide`, re-wraps overflow at full terminal width under the block.
- `timelineMediaCardLineCount`: shared height budget for packing (thumb rows + full-width overflow lines).

### `internal/ui/model.go`
- `postView`: uses `timelineMediaCard` instead of all-narrow `joinSideBySide`.
- `estimatePostLines`: uses `timelineMediaCardLineCount` so `visibleRange` includes wrap-under rows.

### `internal/ui/layout_media_test.go`
- `TestWideTimelineLongBodyWrapsUnderThumb`: asserts 8 beside-thumb rows then full-width continuation.
- `TestVisibleRangeBudgetsWrapUnderLines`: asserts tall Focus media Post still shows neighbors.

## Acceptance criteria

| Criterion | Met |
| --- | --- |
| Long body beside thumb, then full-width under | ✅ |
| Body not forever in narrow column only | ✅ |
| `visibleRange` / packing includes wrap-under lines | ✅ |
| Engagement under full card after continued text | ✅ |

## Out of scope (deferred)

- Multi-image `+N` (Task 03)
- Narrow stacked fallback (Task 04)

## Self-review

**Strengths**
- Shared `timelineMediaCard` / `timelineMediaCardLineCount` keeps render and packing aligned.
- Minimal change at `postView` seam; short-body path unchanged.

**Concerns / follow-ups**
- Overflow re-wrap joins narrow lines with spaces before full-width render; edge cases with intentional hard breaks are unlikely in Post text.
- Full-width under lines use terminal width, not `width - 2` indent-aware budget (matches existing `postBody` convention).

## Commit

```
feat(ui): long media post body wraps under thumb
```

Files: `internal/ui/model.go`, `internal/ui/media_render.go`, `internal/ui/layout_media_test.go`

## Review fix (Important)

**Finding:** In `TestVisibleRangeBudgetsWrapUnderLines`, `posts[5]` has ID `"f"` but the media map was keyed `"g"`, so the test never exercised ready media on the focused post (same bug pattern fixed in `TestTimelinePageKeepsNeighborsWhenFocusHasMedia`).

**Fix:** Changed media map key and `postID` from `"g"` to `"f"`.

**Test output:**

```
go test ./internal/ui/ -run TestVisibleRangeBudgetsWrapUnderLines -count=1
ok  	github.com/local/xeeting/internal/ui	0.007s
```

**Commit:** `test(ui): fix media key in wrap-under packing test`
