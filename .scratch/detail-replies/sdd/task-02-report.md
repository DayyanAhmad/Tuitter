# Task 02 Report — Empty, error, expiry, and stale safety

**Status:** DONE  
**Branch:** main (not pushed)  
**Commit:** `ac4e508` feat(ui): handle empty, error, expiry, and stale Detail replies

## TDD evidence

### RED (tests before implementation)

```
go test ./internal/ui/ -run 'TestDetailEmpty|TestDetailRepliesFetchError|TestDetailRepliesSessionExpiry|TestDetailIgnoresStale' -count=1 -v

--- FAIL: TestDetailEmptyRepliesShowsEmptyState (want "No replies")
--- FAIL: TestDetailRepliesFetchErrorShowsErrorState (want "Could not load replies")
--- PASS: TestDetailRepliesSessionExpiryHardStopsReader
--- PASS: TestDetailIgnoresStaleRepliesAfterEscAndReEnter
```

Empty/error failed because replies section returned blank after settle. Expiry + generation stamp already existed from Task 01 (hardened by locking tests).

### GREEN (after implementation)

```
go test ./internal/ui/ -run 'TestDetailEmpty|TestDetailRepliesFetchError|TestDetailRepliesSessionExpiry|TestDetailIgnoresStale|TestEnterShows|TestEnterOpens|TestDetail' -count=1
ok  	github.com/local/xeeting/internal/ui

go test ./... -count=1
ok (app, kittyimg, session, ui, xclient)
```

## What changed

### `internal/ui/model.go`
- `repliesErr` + `repliesReady` on Model; cleared on Enter / Esc / Timeline reload / Session expire.
- `repliesLoadedMsg`: non-auth errors set `repliesErr` and mark ready; success clears err, stores posts, marks ready; gen mismatch still ignored; `ErrSessionExpired` still `expireSession()` + `tea.Quit`.
- `repliesSection`: loading | error (`Could not load replies: …`) | empty (`No replies` once ready) | list.

### `internal/ui/detail_test.go`
- Empty successful fetch → no spinner, shows `No replies`.
- Non-auth fetch error → error chrome; original Post remains.
- Replies Session expiry → clears posts, re-import message, quits Reader, disables refresh.
- Esc + re-Enter other Post → stale gen ignored; fresh replies apply.

## Acceptance criteria

| Criterion | Met |
| --- | --- |
| Empty replies section when there are no replies (no endless spinner) | ✅ |
| Error state when replies fetch fails (non-auth) | ✅ |
| Session expiry on replies fetch hard-stops like Timeline | ✅ |
| Stale reply results ignored after Esc / re-Enter different Post | ✅ |
| Tests cover empty, error, expiry, and stale generation | ✅ |

## Out of scope (deferred)

- Detail page scroll `j`/`k` (Task 03)
- Load-more `m` (Task 04)
- Photo marker / docs (Task 05)

## Self-review

**Strengths**
- Empty/error only appear after a settled fetch (`repliesReady`), so Detail without a loader stays blank.
- Stale path leaves the new Post’s loading state intact.

**Concerns / follow-ups**
- No in-Detail retry key yet (spec allows retry via re-Enter / browser `o`).
- Zero `ReplyCount` still hits the network; honesty comes from empty settle, not a skip.

## Review follow-up — stale Session expiry

**Finding (Important):** `repliesLoadedMsg` returned early on gen mismatch *before* checking `ErrSessionExpired`, so a late 401/403 after Esc / re-Enter was ignored instead of hard-stopping like Timeline/Like.

**Fix commit:** `8a2fbe8` fix(ui): hard-stop on stale Session expiry from replies fetch

### Change
- Check `errors.Is(err, xclient.ErrSessionExpired)` **before** gen mismatch; still ignore stale successful payloads and non-auth errors when gen mismatches.
- `TestDetailStaleSessionExpiryAfterEscHardStopsReader`: Enter → capture expiry msg → Esc → deliver stale msg → expired + quit.

### Verify

```
go test ./internal/ui/ ./... -count=1
ok (app, kittyimg, session, ui, xclient)
```
