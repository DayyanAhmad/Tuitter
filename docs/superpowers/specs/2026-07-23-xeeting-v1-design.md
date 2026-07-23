# xeeting v1 Design

**Date:** 2026-07-23  
**Status:** draft for review  
**Glossary:** [`CONTEXT.md`](../../../CONTEXT.md)  
**Decisions:** [`docs/adr/`](../../adr/)

## Goal

Ship **xeeting**, a Ghostty-hosted terminal **Reader** for the X home **Timeline**: spacious Focus chrome, first-image **Media**, Like toggles, and Post URL open/copy. Nicest TUI quality over feature breadth.

## Non-goals (v1)

- Compose, reply, repost
- Multi-image / video / GIF
- Official OAuth / developer API
- Embedding via libghostty
- Default browser cookie-jar scraping
- Notifications, search, lists, DMs

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│  Ghostty (host) — Kitty graphics protocol               │
│  ┌───────────────────────────────────────────────────┐  │
│  │  xeeting (Go)                                       │  │
│  │  ┌─────────────┐  ┌──────────────┐  ┌───────────┐ │  │
│  │  │ Session     │  │ X GraphQL    │  │ Reader TUI│ │  │
│  │  │ store       │──│ client       │──│ (Bubble   │ │  │
│  │  │ (encrypted) │  │ (+ media GETs)│  │  Tea)     │ │  │
│  │  └─────────────┘  └──────────────┘  └───────────┘ │  │
│  └───────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────┘
```

Three modules with hard boundaries:

| Module | Responsibility | Does not |
| --- | --- | --- |
| `session` | Import, encrypt/decrypt Session store, expose `auth_token` + `ct0` | Talk to X |
| `xclient` | Home Timeline fetch, Like/unlike, resolve first Media URL, map GraphQL → domain Posts | Render UI |
| `ui` | Bubble Tea Reader: Timeline list, Focus, Lip Gloss chrome, Kitty image placements | Persist secrets or know GraphQL shapes |

Domain types (`Post`, `Timeline`, `Focus`, etc.) live in a small `domain` package used by `xclient` and `ui` — no GraphQL JSON in the TUI.

## Session & auth

1. First launch / missing store → import UI: paste `auth_token` and `ct0`.
2. Persist to Session store (AES-GCM or equivalent; file mode `0600`; key in companion file or derived per ADR `0005`).
3. Optional env override for power users; store remains the default path.
4. On GraphQL **401/403** (or equivalent auth failure): **Session expiry** hard-stop — clear error, require re-import (ADR `0009`). Do not show a silently stale Timeline.

Reference behavior: [public-clis/twitter-cli](https://github.com/public-clis/twitter-cli) (cookies → CSRF header + web bearer + GraphQL). xeeting reimplements the idea in Go; it does not vendor that Python project.

## Timeline & Post model

- v1 Timeline = **home** only.
- Each **Post**: author display name, `@handle`, relative time, text, like count, reply count (display), liked-by-me, optional first Media URL, Post URL.
- **Focus**: exactly one Post index; j/k or arrows move Focus; Like and URL actions apply to Focus.
- Reposts/quotes: show enough to read (author + text); no dedicated quote composer.

## UI / visual design

- Brand: **xeeting** in header (not `xeet`).
- View label: `home` under brand.
- Spacious vertical rhythm (ADR `0007`); few Posts visible; large gaps.
- Focus: left `>` caret + stronger name/handle color (blue accent family, intentional palette — not default purple-AI).
- Footer: `n/total` position + `? help`.
- **Media**: at most first image; Kitty protocol via a Go image helper (e.g. go-termimg or equivalent). If terminal lacks Kitty: skip image or low-fidelity fallback — never crash.
- Target host: **Ghostty 1.3+**. Document that requirement.

## Interactions (v1 keys — provisional)

| Key | Action |
| --- | --- |
| `j` / `↓` | Focus next |
| `k` / `↑` | Focus previous |
| `l` | Toggle Like on Focus |
| `o` | Open Post URL in browser |
| `y` | Copy Post URL |
| `r` | Refresh Timeline |
| `?` | Help overlay |
| `q` | Quit |

Exact bindings can shift in implementation; semantics stay.

## Error handling

- Network blip on refresh: keep last good Timeline, show non-blocking error toast/banner.
- Auth failure: hard-stop (above).
- Media download/decode failure: omit image for that Post; keep text.
- Like failure: revert optimistic UI; show error.

## Testing

- `session`: encrypt/decrypt round-trip; bad passphrase/corruption fails closed.
- `xclient`: fixtures from recorded GraphQL JSON → domain Posts; Like request shape unit-tested with an HTTP test server.
- `ui`: model Focus movement and Like optimistic toggle without a real terminal when practical.
- Manual: Ghostty smoke test for Kitty Media + full Reader loop.

## Success criteria

1. In Ghostty, home Timeline loads with spacious Focus chrome matching the reference *feel*.
2. First image of Media-bearing Posts renders inline via Kitty.
3. Like toggles against a real Session.
4. Open + copy Post URL work from Focus.
5. Dead Session forces re-import; no fake “logged in” state.

## Open implementation details (not product decisions)

- Exact GraphQL query IDs / endpoint paths (discover from twitter-cli + live capture; expect churn).
- Concrete crypto API for Session store.
- Exact Kitty Go library choice.
- Whether Timeline pagination is “load more on scroll” or refresh-replace only in first cut (prefer refresh + cursor pagination if GraphQL exposes it without UI complexity).
