# Task 01 — First-page replies under Detail

**What to build:** Enter opens Detail with the original Post and Media immediately. A background fetch loads the first page of replies; while loading, Detail shows a clear replies loading state; when ready, a flat list of reply rows (DisplayName, @handle, relative time, text, Like/Reply counts — text-only) appears under engagement in API default order.

**Blocked by:** None

**Status:** ready-for-agent

## Acceptance criteria

- [ ] Enter still shows original Post + Media without waiting on replies
- [ ] First-page replies fetch starts on Enter (Session-authenticated)
- [ ] Loading state visible in the replies section until results arrive
- [ ] Replies render flat under engagement (header → body → Media → engagement → replies)
- [ ] Reply rows use Timeline-like chrome without Kitty Media
- [ ] Fixture-backed X client + UI tests cover the happy path

## Spec constraints (verbatim)

- Detail = thread reader; flat list; API default order
- Fetch timing: Post+Media first; replies async first page
- Domain: reuse Post for reply rows
- No pagination key yet (Task 04); no scroll yet (Task 03); no photo marker yet (Task 05) — but reply rows may omit marker
- No compose; Focus stays on original Post
- Seams: UI Detail View + xclient fixture HTTP

## Research hint (twitter-cli)

GraphQL operation `TweetDetail` query id (may churn): `xd_EMdYvB9hfZsZ6Idri0w`  
Path tip: `data.threaded_conversation_with_injections_v2.instructions`  
Variables include `focalTweetId`. See `_research/twitter-cli/twitter_cli/client.py` (`tweet` / TweetDetail) and fixtures under `_research/twitter-cli/tests/`.

Isolate query ID behind xclient like HomeTimeline.

## TDD required

Red → green at UI Detail View seam and xclient fixture seam.
