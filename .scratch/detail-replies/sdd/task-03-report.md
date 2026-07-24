# Task 03 Report — Detail page scroll

**Status:** DONE  
**Branch:** main (not pushed)  
**Commit:** `e0bd307` feat(ui): scroll whole Detail page with j/k

## TDD evidence

### RED (tests before implementation)

```
go test ./internal/ui/ -run 'TestDetailJKAndArrowsScroll|TestDetailScrollKeeps|TestDetailHelpAndFooter|TestDetailScrollPreserves' -count=1

# github.com/local/xeeting/internal/ui [github.com/local/xeeting/internal/ui.test]
internal/ui/detail_test.go:231:11: model.detailScroll undefined (type Model has no field or method detailScroll)
FAIL	github.com/local/xeeting/internal/ui [build failed]
```

### GREEN (after implementation)

```
go test ./internal/ui/ -run 'TestDetailJKAndArrowsScroll|TestDetailScrollKeeps|TestDetailHelpAndFooter|TestDetailScrollPreserves|TestDetailIgnoresJK|TestEnterShows|TestEnterOpens|TestDetail' -count=1
ok  	github.com/local/xeeting/internal/ui

go test ./... -count=1
ok (app, kittyimg, session, ui, xclient)
```

## What changed

### `internal/ui/model.go`
- `detailScroll` line offset on Model; reset on Enter / Esc / Timeline reload / Session expiry.
- In Detail, `j`/`k` and arrows adjust `detailScroll` (clamped); Focus index unchanged.
- `windowedDetailView` slices Detail content (Post + replies) to the terminal content budget; line join preserves per-row Kitty placeholder FG SGR.
- Detail footer includes `j/k scroll`; help lists scroll down/up.

### `internal/ui/detail_test.go`
- Tall reply list + short height: `j` reveals last reply / hides original; `k` restores original; Focus stays put.
- After scroll: Like / `o` / `y` still target original Post; `n`/`p` carousel; Esc → Timeline and resets scroll.
- Help/footer mention scroll.
- Scrolled Detail with multi-row Kitty placeholders keeps per-line FG + reset.

## Acceptance criteria

| Criterion | Met |
| --- | --- |
| `j`/`k` and arrows scroll Detail when content exceeds terminal height | ✅ |
| Like/`o`/`y` still act on original Post only | ✅ |
| `n`/`p` Media carousel still works | ✅ |
| Esc returns to Timeline | ✅ |
| Help/footer reflect scroll in Detail | ✅ |
| Kitty placeholder integrity when scrolling | ✅ |

## Out of scope (deferred)

- Load-more `m` (Task 04)
- Photo marker / docs (Task 05)

## Self-review

**Strengths**
- Scroll is a pure line window over existing Detail layout; Focus/actions unchanged.
- Placeholder FG preserved by slicing lines without re-styling Media blocks.

**Concerns / follow-ups**
- Clamp avail assumes chrome without error banners; Like/URL error lines can slightly shrink the visible window until dismissed.
- Scroll step is one line; no page-up/down yet.

---

## Follow-up — align clamp with View chrome

**Status:** DONE  
**Commit:** `e2f8476` fix(ui): align Detail scroll clamp with View chrome

### Finding
`clampDetailScroll` computed avail from brand/label + footer only, while `View` subtracted `lipgloss.Height(top)` including `loadErr`/`likeErr`/`urlErr` banners. With a banner up, clamp's larger avail → smaller `maxScroll` → last reply lines unreachable.

### Fix
- Shared helpers: `chromeTop()`, `footerBlock()`, `detailContentAvail()` — View and clamp both use `detailContentAvail()`.
- Test: `TestDetailScrollWithErrorBannerReachesLastReply` (likeErr banner → `j` still reaches last reply).

### Verification
```
go test ./internal/ui/ ./... -count=1
ok  	github.com/local/xeeting/internal/ui
ok (app, kittyimg, session, xclient)
```
