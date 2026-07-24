# Detail replies — thread reader

Status: ready-for-agent

Glossary: `CONTEXT.md`  
ADRs: `docs/adr/0012`, `0013` (extend; replies no longer deferred)  
Grilling: Detail + replies agreement (2026-07-24)

## Problem Statement

When I press Enter on a Post, Detail shows that Post and its Media carousel, but not the discussion. Reply counts tease a conversation I cannot read without leaving for the browser (`o`). I want to stay in tuitter and read replies under the Post.

## Solution

Detail becomes a **thread reader**: the Focused Post (header, body, Media carousel, engagement) stays on top; a flat list of replies loads underneath asynchronously (first page in the background after Enter). Replies are text-only (with a small photo marker when Media exists). I scroll the whole Detail page with `j`/`k`; Focus and Like/`o`/`y` stay on the original Post; `n`/`p` still cycle that Post’s Media. An explicit key loads the next page of replies. Compose stays out of scope.

## User Stories

1. As a Reader, I want Enter to open Detail for the Focused Post, so that I can inspect one Post deeply.
2. As a Reader, I want Detail to show the original Post’s text and engagement immediately, so that I am not blocked on network for the main content.
3. As a Reader, I want the original Post’s Media carousel to keep working with `n`/`p`, so that multi-image Posts remain usable.
4. As a Reader, I want replies to appear under the original Post after a short load, so that I can read the discussion without leaving the TUI.
5. As a Reader, I want a clear loading state for replies, so that I know the fetch is in progress.
6. As a Reader, I want a clear empty state when a Post has no replies, so that I do not wait forever.
7. As a Reader, I want a clear error state when replies fail to load, so that I can retry or open the browser.
8. As a Reader, I want replies in a flat list (no indent tree), so that the TUI stays scannable.
9. As a Reader, I want reply order to follow X’s default ranking from the API, so that it matches the web’s “relevant” discussion.
10. As a Reader, I want each reply to show DisplayName, @handle, relative time, text, and Like/Reply counts, so that replies feel like Posts I already understand.
11. As a Reader, I want reply rows to stay text-only, so that Detail Media stays focused on the original Post.
12. As a Reader, I want a small marker (e.g. photo count) when a reply has Media, so that I know there is more in the browser.
13. As a Reader, I want layout order header → body → Media → engagement → replies, so that Detail matches today’s Post shape with replies appended.
14. As a Reader, I want `j`/`k` (or arrows) to scroll the whole Detail page, so that I can move through long reply lists.
15. As a Reader, I want Focus to remain on the original Post in Detail, so that Like/`o`/`y` do not silently act on a reply.
16. As a Reader, I want `l` to Like/unlike only the original Post in Detail, so that reply interaction stays deferred.
17. As a Reader, I want `o`/`y` to open/copy the original Post URL, so that URL actions stay predictable.
18. As a Reader, I want Esc to return to the Timeline, so that leaving Detail is unchanged.
19. As a Reader, I want an explicit key (e.g. `m`) to load the next page of replies when more exist, so that I control network use.
20. As a Reader, I want a footer/hint when more replies are available, so that I discover the load-more key.
21. As a Reader, I want the first page of replies only on Enter (not every page), so that Detail opens quickly.
22. As a Reader, I want replies fetch to use my Session cookies, so that I see what my account can see.
23. As a Reader, I want Session expiry during reply fetch to hard-stop like Timeline fetch, so that auth failures stay consistent.
24. As a Reader, I want quitting Detail mid-fetch to cancel or ignore stale reply results, so that switching Posts does not show the wrong thread.
25. As a Reader, I want refreshing or re-entering Detail to reload replies for that Post, so that I can pull newer discussion.
26. As a Reader, I want help (`?`) to list Detail reply scroll and load-more keys, so that I can learn without docs.
27. As a Ghostty user, I want Kitty Media for the original Post to keep working while replies render as text, so that images do not regress.
28. As a Reader, I do not want an in-TUI compose box, so that this slice stays a Reader not a composer.
29. As a Reader, I do not want nested reply trees in this slice, so that layout stays simple.
30. As a Reader, I do not want Focus moving onto individual replies yet, so that action targets stay obvious.
31. As a Reader, I want reply text to wrap within the terminal width, so that long replies remain readable.
32. As a Reader, I want relative timestamps on replies, so that I can judge freshness.
33. As a Reader, when ReplyCount on the original Post is zero, I want an honest empty replies section (not an endless spinner), so that the UI matches the count when possible.
34. As a Reader, I want pagination to stop cleanly when the API reports no further cursor, so that `m` does not no-op mysteriously forever.
35. As a developer agent, I want fixture-backed GraphQL reply tests, so that mapping stays stable as query IDs churn.

## Implementation Decisions

- **Product shape:** Detail = thread reader (original Post + Media + flat replies). Not parent-chain conversation, not replies-first.
- **Modules:** Extend the X client with a conversation/replies fetch (Session-authenticated GraphQL, injectable base URL for fixtures). Extend the Reader UI Detail mode to hold reply list state, loading/error, pagination cursor, and scroll offset. Domain continues to use Post for reply rows (same fields; MediaURLs may be non-empty for marker only).
- **Fetch timing:** On Enter, render original Post + Media immediately; start first-page replies fetch in the background; apply results only if still viewing that Post/generation.
- **Pagination:** First page on enter; further pages via explicit key **`m`** (documented in help/footer). Keep cursor/opaque next token from the API; do not client-side re-sort.
- **Ordering:** Use API default ranking; no newest/oldest client sort in this slice.
- **Nesting:** Flat list only.
- **Navigation:** In Detail, `j`/`k` and arrows scroll the Detail viewport (Post + replies). Focus index for actions remains the Timeline Focus Post (original). `n`/`p` Media carousel unchanged. Esc back. Like/`o`/`y` target original Post only.
- **Reply Media:** Do not render Kitty images for replies; if `MediaURLs` non-empty, show a compact text marker (e.g. photo count).
- **Layout:** header → body → Media (if any) → engagement → replies section (loading | empty | error | list).
- **Auth errors:** Map 401/403 on replies fetch to Session expiry hard-stop (same Reader behavior as Timeline).
- **Compose:** Not implemented.
- **ADR note:** ADR 0012’s “replies deferred” is superseded by this spec for Detail; keep Media carousel decisions. Prefer a short new ADR when implementing.

## Testing Decisions

- Good tests assert external behavior through public seams (rendered Detail `View`, key Update effects, client outputs), not internal map keys or GraphQL JSON field names beyond fixtures.
- **Primary seam:** Reader UI Detail — Enter, async replies appear, layout order, scroll keys, `m` pagination, Focus/actions stay on original Post, Media `n`/`p`, text-only reply markers, empty/loading/error. Prior art: `detail_test.go`, layout/media View tests.
- **Secondary seam:** X client conversation/replies loader — fixture HTTP server; returns Posts + next cursor; session expiry. Prior art: home Timeline client tests with HTTP fixtures in the X client package.

## Out of Scope

- Nested reply trees / indent levels
- Moving Focus onto reply rows; Like/open/copy on a reply
- Parent Post / conversation chain above the Focused Post
- In-TUI compose / reply creation
- Kitty (or other) inline images on reply rows
- Client-side re-sort of replies
- Infinite auto-fetch on scroll
- Quote-posts / repost UI beyond whatever the flat reply stream already includes as Posts
- Changing Timeline behavior

## Further Notes

- Query IDs and GraphQL operation names for tweet detail / conversation will churn; isolate behind the X client the way Home Timeline is isolated.
- Scroll implementation should preserve Kitty unicode-placeholder integrity for the original Post’s Media (avoid SGR/layout bugs that previously crushed Timeline thumbs).
- Exact load-more key is **`m`**; if it conflicts in practice, change via a tiny follow-up — do not bikeshed in implementation.
- After ship, update `CONTEXT.md` Detail definition to mention replies (still avoid calling Detail a “Thread” as the domain noun if CONTEXT keeps that avoid-list; “replies under Detail” is fine).
