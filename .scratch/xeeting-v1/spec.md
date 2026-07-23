# xeeting v1 — Timeline Reader

Status: ready-for-agent

Glossary: `CONTEXT.md`  
ADRs: `docs/adr/0001`–`0010`  
Design notes: `docs/superpowers/specs/2026-07-23-xeeting-v1-design.md`

## Problem Statement

I want a beautiful terminal Twitter/X experience in Ghostty: a calm home Timeline with clear Focus, inline images, and light interaction (Like) — without the developer-portal OAuth grind of old xeet, and without building against libghostty. Existing public tools are either a plain composer (old xeet) or a capable but not “pretty TUI” cookie CLI (twitter-cli). Nothing in this repo yet delivers that Reader.

## Solution

**xeeting** is a Go terminal Reader that runs inside Ghostty. It stores Session cookies (`auth_token` + `ct0`) in an encrypted Session store, loads the home Timeline via X web GraphQL, renders a spacious Charm (Bubble Tea / Lip Gloss) UI with first-image Media over the Kitty graphics protocol, supports Like/unlike on Focus, and can open or copy a Post URL. Auth failure hard-stops and forces re-import. Compose, multi-image, video, and official OAuth are out of v1.

## User Stories

1. As a Ghostty user, I want to launch `xeeting` and see a branded Reader chrome, so that the tool feels like a product not a script.
2. As a first-time user, I want to paste `auth_token` and `ct0` once, so that I can use my existing X web login without a developer app.
3. As a returning user, I want xeeting to unlock my Session store automatically, so that I do not re-paste cookies every launch.
4. As a power user, I want optional env overrides for Session cookies, so that I can script or avoid writing a store in some environments.
5. As a user, I want Session cookies encrypted at rest with restricted file permissions, so that a leaked home directory is less catastrophic.
6. As a user, I want the home Timeline to load on start when Session is valid, so that I can start reading immediately.
7. As a user, I want each Post to show display name, `@handle`, relative time, and text, so that I can scan the Timeline like the web.
8. As a user, I want like and reply counts on each Post, so that I can gauge engagement at a glance.
9. As a user, I want to see whether I already Liked a Post, so that Like toggles are not guesswork.
10. As a user, I want at most the first image of a Post shown inline, so that the Timeline stays calm and pretty.
11. As a Ghostty user, I want that image rendered via Kitty graphics, so that Media looks crisp in the terminal.
12. As a user on a non-Kitty terminal, I want xeeting to degrade without crashing (skip or fallback), so that text Timeline still works.
13. As a user, I want large vertical spacing between Posts, so that the UI feels luxurious and readable.
14. As a user, I want a clear Focus indicator (`>` and stronger colors) on exactly one Post, so that I know what keys will act on.
15. As a user, I want to move Focus with `j`/`k` or arrows, so that keyboard navigation is familiar.
16. As a user, I want a footer showing Focus position like `n/total`, so that I know where I am in the Timeline.
17. As a user, I want `?` to show help for keys, so that I can learn the Reader without leaving the TUI.
18. As a user, I want to press a key to Like or unlike the Focused Post, so that I can engage without opening the browser.
19. As a user, I want Like to feel immediate (optimistic) and revert on failure, so that the UI stays responsive and honest.
20. As a user, I want to open the Focused Post’s Post URL in my system browser, so that I can see threads and extras the TUI omits.
21. As a user, I want to copy the Focused Post URL to the clipboard, so that I can share or paste elsewhere.
22. As a user, I want to refresh the Timeline on demand, so that I can pull new Posts without restarting.
23. As a user, I want a transient error if refresh fails for network reasons while keeping the last good Timeline, so that a blip does not wipe my view.
24. As a user, I want Session expiry (auth rejection) to hard-stop with a clear error and require Session store re-import, so that I never think I am logged in when I am not.
25. As a user, I want Media download failures to omit the image but keep the Post text, so that one bad asset does not break the Timeline.
26. As a user, I want reposts/quotes to remain readable (author + text) in the Timeline, so that boosted content is not invisible.
27. As a user, I want to quit cleanly with `q`, so that the terminal is left usable.
28. As a developer, I want GraphQL responses mapped into domain Posts (not raw JSON in the TUI), so that UI code stays stable when X payload shapes shift behind a client boundary.
29. As a developer, I want the X client port testable with fixtures and an HTTP double, so that Timeline parsing and Like behavior can be verified without live X.
30. As a developer, I want Session store crypto round-trips tested, so that corruption or tampering fails closed.
31. As a user reading docs, I want Ghostty 1.3+ called out as the target host, so that I know where the pretty Media path works best.
32. As a user who typed wrong cookies, I want import validation (failed authenticated probe or clear reject) before treating Session as good, so that I fix mistakes early.
33. As a user mid-session, I want Like failures surfaced without exiting the whole app (unless auth-expired), so that transient API errors are recoverable.
34. As a user scrolling a long home Timeline, I want enough Posts loaded to browse usefully (refresh and/or cursor pagination if simple), so that v1 is not a single short page if the API allows more.
35. As a maintainer, I want compose/reply/OAuth/libghostty explicitly out of scope, so that agents do not expand v1 into a second product.

## Implementation Decisions

- **Product:** Binary and UI brand name is **xeeting** (ADR 0010). v1 is a Timeline **Reader** only (ADR 0001).
- **Language/UI:** Go with Charm Bubble Tea + Lip Gloss for the Reader; Kitty graphics protocol for inline Media under Ghostty as host — not libghostty (ADR 0004).
- **Auth:** Web **Session** via `auth_token` + **ct0** against X web GraphQL; not official OAuth/API v2 (ADR 0002). Behavior inspired by public twitter-cli; reimplement in Go.
- **Session store:** One-time import into an encrypted local Session store; optional env override; do not default to scraping browser cookie DBs (ADR 0005).
- **Modules (logical):**
  - **session** — import UI data path, encrypt/decrypt Session store, expose cookie pair.
  - **xclient** — home Timeline fetch, Like/unlike, first Media URL resolution, GraphQL → domain Posts; detects Session expiry.
  - **ui** — Reader TUI (Timeline, Focus, chrome, Kitty placements); no GraphQL JSON, no secret persistence.
  - **domain** — shared vocabulary types (Post, Timeline, Focus, Media metadata, Post URL).
- **X client port (primary test seam):** Operations like `LoadHomeTimeline(session) ([]Post, error)` and `ToggleLike(session, post, liked bool) error` (names flexible) over an injectable HTTP transport. Auth failures map to a distinct Session expiry error.
- **Post fields (v1):** display name, handle, relative time, text, like count, reply count (display), liked-by-me, optional first Media URL, Post URL.
- **Media:** Render at most the first image; video/GIF/multi-image deferred (ADR 0006).
- **Layout:** Spacious Timeline; strong Focus caret and accent coloring; footer position + help (ADR 0007).
- **Mutations:** Like/unlike only (ADR 0003).
- **Escape hatches:** Open Post URL in browser + copy to clipboard from Focus (ADR 0008).
- **Session expiry:** Hard-stop; require re-import; no silently stale Timeline (ADR 0009).
- **Provisional keys:** Focus j/k/arrows; Like `l`; open `o`; copy `y`; refresh `r`; help `?`; quit `q` (bindings may change; semantics stay).
- **GraphQL details:** Query IDs and paths are implementation discovery (twitter-cli + capture); expect churn — isolate behind xclient.
- **Pagination:** Prefer simple refresh; add cursor “load more” only if it stays thin.

## Testing Decisions

- **Good tests** assert external behavior at the seam: given fixtures/transport + Session, domain Posts and errors are correct. Do not assert Lip Gloss strings, Bubble Tea internals, or exact GraphQL wire formatting beyond what the client must send (headers/cookies/CSRF) when that is part of the contract.
- **Primary seam — xclient:** Recorded home Timeline JSON → Posts (including first Media URL and Post URL). Like/unlike against an HTTP test server (assert path/headers/body intent). Auth error responses → Session expiry signal.
- **Secondary — session store:** Encrypt/decrypt round-trip; garbage ciphertext fails closed. Keep small.
- **UI:** Prefer thin model tests for Focus movement and optimistic Like revert if cheap; otherwise Ghostty manual smoke for chrome + Kitty Media.
- **Prior art:** No production tests in this repo yet. Research clone `_research/twitter-cli/tests/` (fixtures under `tests/fixtures/home_timeline.json`, etc.) is reference for GraphQL fixture shape — adapt, do not require Python.

## Out of Scope

- Composing Posts, replies, quote-posts, reposts as actions
- Multi-image carousels, video, GIF playback
- Official X developer OAuth / API v2 as the v1 auth path
- libghostty / embedding a terminal
- Default auth via live browser cookie-store scraping
- Notifications, search, lists, communities, DMs, bookmarks, profile views as primary surfaces
- Full in-TUI thread browser (browser open is the escape hatch)
- Non-home Timelines as v1 requirement
- Windows-first support (Linux + Ghostty is the design target)

## Further Notes

- Reference aesthetic: spacious home Timeline with ASCII/brand header, blue accents, Focus caret, inline full-color image (Kitty under Ghostty).
- Old [melqtx/xeet](https://github.com/melqtx/xeet) is Go Charm but composer + OAuth — use only as Charm/crypto inspiration, not as the product.
- Cookie auth violates X ToS “published interfaces” expectations; treat Session as full account access; never commit secrets.
- Tracker for this work: local markdown under `.scratch/xeeting-v1/` (no GitHub Issues configured for this repo yet).
