# 04 — Load more with `m`

**What to build:** When more replies exist, Detail shows a footer/hint; pressing `m` loads the next page and appends it. When the API reports no further cursor, further `m` presses stop cleanly. Help lists `m`.

**Blocked by:** 01 — First-page replies under Detail

**Status:** done

- [x] Hint/footer indicates more replies when a next cursor exists
- [x] `m` fetches and appends the next page in API order
- [x] No cursor → `m` does not spin forever or error noisily
- [x] Help documents `m`
- [x] Tests cover pagination happy path and end-of-list
