# Task 04 Report — Load more with `m`

**Status:** DONE  
**Branch:** main (not pushed)  
**Commit:** `604472c` feat(ui): load more Detail replies with m

## TDD evidence

### RED (tests before implementation)

```
go test ./internal/ui/ -run 'TestDetailShowsLoadMore|TestDetailMAppends|TestDetailMWithNoCursor|TestDetailHelpListsLoadMore' -count=1

# github.com/local/xeeting/internal/ui [github.com/local/xeeting/internal/ui.test]
internal/ui/detail_test.go:…: *fakeRepliesLoader does not implement RepliesLoader
		have LoadReplies(context.Context, string, string) ([]domain.Post, string, error)
		want LoadReplies(context.Context, string) ([]domain.Post, error)
FAIL	github.com/local/xeeting/internal/ui [build failed]
```

### GREEN (after implementation)

```
go test ./internal/ui/ -run 'TestDetailShowsLoadMore|TestDetailMAppends|TestDetailMWithNoCursor|TestDetailHelpListsLoadMore|TestEnterShows|TestDetailEmpty|TestDetailReplies|TestDetailHelpAndFooter|TestDetailJK' -count=1
ok  	github.com/local/xeeting/internal/ui

go test ./... -count=1
ok (app, kittyimg, session, ui, xclient)
```

## What changed

### `internal/ui/model.go` + `detail_test.go`
- `RepliesLoader.LoadReplies` now takes `(postID, cursor)` and returns `(posts, nextCursor, err)`.
- Model stores `repliesCursor`; cleared on Enter / Esc / Timeline reload / Session expiry.
- First page still loads on Enter; `m` in Detail fetches next page when cursor non-empty and not already loading, then appends in API order.
- Replies section keeps existing rows while loading more; shows `More replies · press m` when a cursor exists; full-section loading only for the empty first-page fetch.
- Footer shows `m more` only when a next cursor exists; Detail help always lists `m` / load more replies.
- No cursor → `m` is a no-op (no cmd, no spinner).

### `internal/app/app.go`
- `timelineLoader.LoadReplies` passes cursor through to `LoadTweetReplies` and returns `NextCursor`.

### X client
- No change — Task 01 already returned `NextCursor` and accepted a cursor on `LoadTweetReplies`.

## Acceptance criteria

| Criterion | Met |
| --- | --- |
| Hint/footer when next cursor exists | ✅ |
| `m` appends next page in API order | ✅ |
| No cursor → `m` does not spin forever | ✅ |
| Help documents `m` | ✅ |
| Tests cover pagination + end-of-list | ✅ |

## Out of scope (deferred)

- Photo marker on replies (Task 05)
- CONTEXT.md / ADR updates

## Self-review

**Strengths**
- Pagination is explicit (`m`) with discoverable hint + conditional footer; first page unchanged.
- Load-more keeps visible replies (no wipe-to-spinner); end-of-list clears hint via empty cursor.

**Concerns / follow-ups**
- Load-more errors keep prior replies and show an error under the list; no dedicated retry key beyond pressing `m` again (cursor retained on error).
- Footer still shows `m more` while a load-more request is in flight (cursor not cleared until success).

---

## Follow-up — assert load-more hint specifically

**Status:** DONE  
**Commit:** `bdccb24` test(ui): assert load-more hint specifically

### Finding
`TestDetailShowsLoadMoreHintWhenCursorExists` (and help) used `Contains(..., "m")`, which also matches the substring inside `media` in the Detail footer (`n/p media`). Assertions could pass without the real load-more hint.

### Fix
- View: assert `More replies · press m`
- Footer: assert `m more`
- Help: assert `m      load more replies`

### Verification
```
go test ./internal/ui/ -run 'LoadMore|More' -count=1
ok  	github.com/local/xeeting/internal/ui

go test ./... -count=1
ok (app, kittyimg, session, ui, xclient)
```
