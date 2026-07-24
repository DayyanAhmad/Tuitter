# 01 — First-page replies under Detail

**What to build:** Enter opens Detail with the original Post and Media immediately. A background fetch loads the first page of replies; while loading, Detail shows a clear replies loading state; when ready, a flat list of reply rows (DisplayName, @handle, relative time, text, Like/Reply counts — text-only) appears under engagement in API default order.

**Blocked by:** None — can start immediately.

**Status:** done

- [x] Enter still shows original Post + Media without waiting on replies
- [x] First-page replies fetch starts on Enter (Session-authenticated)
- [x] Loading state visible in the replies section until results arrive
- [x] Replies render flat under engagement (header → body → Media → engagement → replies)
- [x] Reply rows use Timeline-like chrome without Kitty Media
- [x] Fixture-backed X client + UI tests cover the happy path
