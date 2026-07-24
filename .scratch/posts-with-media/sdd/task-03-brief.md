# Task 03 — Multi-image +N hint

**What to build:** Timeline still shows only the first image for a Media Post, but when a Post has more than one photo, the card shows a clear `+N` hint for how many extra images exist. Detail carousel (`n`/`p`) stays as today.

**Blocked by:** 01 (done)

**Status:** ready-for-agent

## Acceptance criteria

- [ ] Single-image Media Posts show no `+N` hint
- [ ] Multi-image Media Posts show `+N` where N is the count of images beyond the first
- [ ] Timeline still renders only the first image
- [ ] Detail still cycles all images with existing keys

## Exact values

- Hint format: `+N` where N = `len(MediaURLs) - 1` (e.g. 3 photos → `+2`)
- Place hint on the Timeline card in a sensible spot (text column or near thumb) — visible in View
- No avatars, no replies, no Detail side-by-side

## Test seam (TDD)

`internal/ui` View/postView tests.

## Out of scope

- Narrow stacked fallback (Task 04)
- Showing multiple thumbs
