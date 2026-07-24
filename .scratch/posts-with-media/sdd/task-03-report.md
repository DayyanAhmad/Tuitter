# Task 03 Report — Multi-image +N hint

**Status:** DONE  
**Branch:** main (not pushed)

## TDD evidence

### RED (tests before implementation)

```
go test ./internal/ui/ -run 'TestWideTimelineSingleImageNoExtraHint|TestWideTimelineMultiImageShowsExtraHint|TestDetailMultiImageNoExtraHint' -count=1

--- FAIL: TestWideTimelineMultiImageShowsExtraHint
    3-image Post should show +2 hint
    (view had MEDIA + album but no +2)
```

### GREEN (after implementation)

```
go test ./internal/ui/ -run 'TestWideTimelineSingleImageNoExtraHint|TestWideTimelineMultiImageShowsExtraHint|TestDetailMultiImageNoExtraHint' -count=1
ok  	github.com/local/xeeting/internal/ui	0.009s

go test ./... -count=1
ok  	github.com/local/xeeting/internal/app	0.012s
ok  	github.com/local/xeeting/internal/kittyimg	0.005s
ok  	github.com/local/xeeting/internal/session	0.010s
ok  	github.com/local/xeeting/internal/ui	0.022s
ok  	github.com/local/xeeting/internal/xclient	0.015s
```

## What changed

### `internal/ui/media_render.go`
- `mediaExtraHint`: returns `+N` where N = `len(urls)-1`, empty for single-image.
- `overlayThumbHint`: right-aligns hint on the thumb block's last row using `metaStyle`.

### `internal/ui/model.go`
- `postView` wide Timeline path: overlays hint on thumb before `timelineMediaCard`.
- `postView` stacked Timeline path: same overlay on media line (narrow fallback pre-Task 04).
- Detail path unchanged; hint suppressed outside Timeline mode.

### `internal/ui/layout_media_test.go`
- `TestWideTimelineSingleImageNoExtraHint`: no `+` for one photo.
- `TestWideTimelineMultiImageShowsExtraHint`: three photos → `+2` in view.
- `TestDetailMultiImageNoExtraHint`: Detail carousel unchanged, no Timeline hint.

## Acceptance criteria

| Criterion | Met |
| --- | --- |
| Single-image shows no `+N` | ✅ |
| Multi-image shows `+N` (len−1) | ✅ |
| Timeline still renders first image only | ✅ |
| Detail cycles all images with existing keys | ✅ |

## Out of scope (deferred)

- Narrow stacked fallback polish (Task 04)

## Self-review

**Strengths**
- Hint lives on thumb bottom-right — visible without crowding body text.
- Shared helpers keep wide and stacked Timeline paths consistent.

**Concerns / follow-ups**
- Hint overlays last thumb row; very wide styled hints could crowd small thumbs (unlikely at `+N` sizes).
- Stacked narrow path gets hint now; Task 04 may refine placement.

## Commit

```
feat(ui): show +N hint on multi-image Timeline cards
```

Files: `internal/ui/media_render.go`, `internal/ui/model.go`, `internal/ui/layout_media_test.go`
