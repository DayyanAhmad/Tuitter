# Task 05 Report — Reply photo marker + docs polish

**Status:** DONE  
**Branch:** main (not pushed)  
**Commit:** `1556c5d` feat(ui): mark reply photos and document Detail replies

## TDD evidence

### RED (tests before implementation)

```
go test ./internal/ui/ -run 'TestDetailReplyPhotoMarkerNoKitty' -count=1

--- FAIL: TestDetailReplyPhotoMarkerNoKitty (0.00s)
    detail_test.go:811: reply with one MediaURL should show photo marker:
        ...
          single photo reply
          Like 0 · Reply 0
        ...
FAIL
```

### GREEN (after implementation)

```
go test ./internal/ui/ -run 'TestDetailReplyPhotoMarkerNoKitty' -count=1
ok  	github.com/local/xeeting/internal/ui

go test ./... -count=1
ok (app, kittyimg, session, ui, xclient)
```

## What changed

### `internal/ui/model.go` + `detail_test.go`
- `replyRowView` shows a compact text marker when `MediaURLs` is non-empty: `1 photo` / `N photos`.
- No Kitty path for reply rows (unchanged; covered by assertion).
- Test covers one-photo, multi-photo, text-only (no marker), and no Kitty sequences.

### Docs
- New ADR `docs/adr/0015-detail-replies-thread-reader.md` — Detail as thread reader; supersedes 0012’s “replies deferred”.
- `CONTEXT.md` Detail blurb mentions flat replies + photo-count marker (still avoids “Thread” as domain noun).

## Acceptance criteria

| Criterion | Met |
| --- | --- |
| MediaURLs on reply → compact photo/count marker | ✅ |
| No Kitty on replies | ✅ |
| ADR notes Detail replies (0012 deferred superseded) | ✅ |
| CONTEXT.md Detail mentions replies | ✅ |
| Test covers photo marker | ✅ |

## Self-review

**Strengths**
- Marker is pure text via existing `metaStyle`; zero Media/Kitty coupling for replies.
- Docs stay short and aligned with prior ADR style.

**Concerns / follow-ups**
- Marker wording (`1 photo` / `N photos`) is English-only; fine for v1 chrome consistency.
- Original Post still uses Kitty; only reply rows use the text marker (intentional).
