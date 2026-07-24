# Task 01 Report — First-page replies under Detail

**Status:** DONE  
**Branch:** main (not pushed)  
**Commit:** `51ef493` feat: load first-page replies under Detail

## TDD evidence

### RED (tests before implementation)

```
go test ./internal/xclient/ -run 'TestLoadTweetReplies' -count=1

# github.com/local/xeeting/internal/xclient [github.com/local/xeeting/internal/xclient.test]
internal/xclient/client_test.go:208:48: New(...).LoadTweetReplies undefined
internal/xclient/client_test.go:259:47: New(...).LoadTweetReplies undefined
FAIL	github.com/local/xeeting/internal/xclient [build failed]

go test ./internal/ui/ -run 'TestEnterShowsPostThenLoadingThenReplies' -count=1

# github.com/local/xeeting/internal/ui [github.com/local/xeeting/internal/ui.test]
internal/ui/detail_test.go:124:30: ...WithRepliesLoader undefined
FAIL	github.com/local/xeeting/internal/ui [build failed]
```

### GREEN (after implementation)

```
go test ./internal/xclient/ -run 'TestLoadTweetReplies|TestLoadHomeTimeline' -count=1
ok  	github.com/local/xeeting/internal/xclient	0.017s

go test ./internal/ui/ -run 'TestEnterShowsPostThenLoadingThenReplies|TestEnterOpensDetail|TestDetail' -count=1
ok  	github.com/local/xeeting/internal/ui	0.010s

go test ./... -count=1
ok  	github.com/local/xeeting/internal/app	0.014s
ok  	github.com/local/xeeting/internal/kittyimg	0.004s
ok  	github.com/local/xeeting/internal/session	0.006s
ok  	github.com/local/xeeting/internal/ui	0.022s
ok  	github.com/local/xeeting/internal/xclient	0.017s
```

## What changed

### `internal/xclient/client.go` + `testdata/tweet_detail.json`
- Added `LoadTweetReplies` (GraphQL `TweetDetail`, query id isolated as `tweetDetailQuery`).
- Parses `threaded_conversation_with_injections_v2` nested `items` (+ flat `itemContent`); excludes focal tweet; returns `ConversationPage{Posts, NextCursor}`.
- Maps 401/403 → `ErrSessionExpired`.

### `internal/ui/model.go` + `detail_test.go`
- `RepliesLoader` seam + `WithRepliesLoader`.
- Enter: Detail shows Post+Media immediately; sets loading; starts async replies cmd (generation-stamped).
- Detail layout: post (header→body→Media→engagement) then replies section (`Loading replies…` | flat text-only rows).
- Esc / Timeline reload / Session expiry clear reply state.

### `internal/app/app.go`
- `timelineLoader.LoadReplies` wraps `LoadTweetReplies`; wired via `WithRepliesLoader(loader)`.

## Acceptance criteria

| Criterion | Met |
| --- | --- |
| Enter shows original Post + Media without waiting on replies | ✅ |
| First-page replies fetch starts on Enter (Session-authenticated) | ✅ |
| Loading state visible until results arrive | ✅ |
| Replies render flat under engagement | ✅ |
| Reply rows Timeline-like chrome without Kitty Media | ✅ |
| Fixture-backed X client + UI tests cover happy path | ✅ |

## Out of scope (deferred)

- Empty / error / expiry / stale handling UI (Task 02)
- Detail page scroll `j`/`k` (Task 03)
- Load-more `m` (Task 04) — `NextCursor` returned but unused in UI
- Photo marker on replies (Task 05)
- CONTEXT.md / help docs updates

## Self-review

**Strengths**
- Matches HomeTimeline fixture/auth patterns; query ID isolated.
- Async Enter path keeps Post visible; generation guards stale results lightly.

**Concerns / follow-ups**
- Reply fetch errors currently clear loading with an empty list (no error chrome yet — Task 02).
- `NextCursor` not exposed on UI Model yet (Task 04).
- TweetDetail feature flags are a minimal subset; live X may need richer flags if responses thin out.

## Review follow-up (tests only)

Addressed Important review findings in `TestEnterShowsPostThenLoadingThenReplies`:

1. Assert reply `RelativeTime` (`2m`) appears in the view.
2. After Enter, seed ready Media placeholders on the original Post; assert body → Media → engagement order while loading is shown and replies are still absent.
3. Assert reply A (`first reply body`) appears before reply B (`second reply body`); full order becomes body → Media → engagement → replies.

```
go test ./internal/ui/ -run TestEnterShows -count=1
ok  	github.com/local/xeeting/internal/ui	0.007s

go test ./... -count=1
ok (ui, app, kittyimg, session, xclient)
```

**Commit:** `test(ui): strengthen Detail first-page replies assertions`
