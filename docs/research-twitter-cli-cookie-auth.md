# Research: twitter-cli cookie / `ct0` authentication

**Date:** 2026-07-23  
**Primary target:** [https://github.com/public-clis/twitter-cli](https://github.com/public-clis/twitter-cli)  
**Comparison:** [https://github.com/melqtx/xeet](https://github.com/melqtx/xeet) (older OAuth 1.0a / developer-keys TUI)  
**Local clones (shallow):** `_research/twitter-cli` @ `7c634e0d396b1e7af9f63315b414925fe4f29ae7`, `_research/xeet` @ `25b61c8d1cba3d5150de3104293b6c8aafa1fff9`

---

## 1. What is this project?

| Field | Finding | Source |
| --- | --- | --- |
| Repo | `public-clis/twitter-cli` (Python, Apache-2.0). Metadata: description “A CLI for Twitter/X — feed, bookmarks, and user timeline in terminal”; language Python; license Apache-2.0 | [GitHub API `repos/public-clis/twitter-cli`](https://api.github.com/repos/public-clis/twitter-cli); [_research/twitter-cli/pyproject.toml](_research/twitter-cli/pyproject.toml) |
| Upstream branding | Package metadata / README still point at **jackwener/twitter-cli** (Homepage, CI badge, clone URLs). `public-clis` clone content matches that project lineage | [_research/twitter-cli/pyproject.toml](_research/twitter-cli/pyproject.toml) `project.urls`; [_research/twitter-cli/README.md](_research/twitter-cli/README.md) lines 3–14, 77–79 |
| Language / packaging | Python ≥3.10; CLI entrypoint `twitter` → `twitter_cli.cli:cli`; deps include `browser-cookie3`, `curl_cffi`, `xclienttransaction`, Click, Rich | [_research/twitter-cli/pyproject.toml](_research/twitter-cli/pyproject.toml) |
| Purpose (README) | Terminal-first CLI for X/Twitter: read feeds, bookmarks, search, tweet detail, articles, lists, users; write (post/reply/quote/delete/like/retweet/bookmark/follow); **no API keys** — cookie auth instead | [_research/twitter-cli/README.md](_research/twitter-cli/README.md) “A terminal-first CLI… without API keys”; Features / Auth sections |
| Version at clone | `0.8.6` | [_research/twitter-cli/pyproject.toml](_research/twitter-cli/pyproject.toml) `version` |

**README summary:** Install via `uv tool install twitter-cli` / pipx; auth from env or browser cookies; commands like `twitter feed`, `twitter search`, `twitter post`; optional YAML/JSON for agents; anti-detection notes (TLS impersonation, transaction IDs, jitter, proxy).

---

## 2. How cookie / `ct0` auth works in their code

### 2.1 Where cookies come from

Auth priority is documented and implemented as:

1. **Environment variables** `TWITTER_AUTH_TOKEN` + `TWITTER_CT0` (both required together)
2. Else **auto-extract from a local browser** via `browser-cookie3` (Arc → Chrome → Edge → Firefox → Brave by default; overridable with `TWITTER_BROWSER`; Chrome profile via `TWITTER_CHROME_PROFILE`)

Sources: [_research/twitter-cli/README.md](_research/twitter-cli/README.md) “Authentication”; [_research/twitter-cli/twitter_cli/auth.py](_research/twitter-cli/twitter_cli/auth.py) `get_cookies()`, `load_from_env()`, `extract_from_browser()`.

**Not** a separate “export cookies to Netscape file” UX in-tree: extraction reads the browser cookie database (Chromium `Cookies` SQLite under profile dirs; Firefox via `browser_cookie3.firefox`). Manual path is pasting values into env vars after copying from DevTools / another exporter.

Browser mode prefers **all** cookies for `x.com` / `twitter.com` domains, not only the two secrets:

- Required pair: `auth_token`, `ct0`
- Optional: `cookie_string` = `"; ".join(name=value)` of every Twitter-domain cookie found

Source: [_research/twitter-cli/twitter_cli/auth.py](_research/twitter-cli/twitter_cli/auth.py) `_extract_cookies_from_jar()` (lines ~166–186).

CLI wiring: `get_cookies()` → `TwitterClient(auth_token, ct0, …, cookie_string=…)`.

Source: [_research/twitter-cli/twitter_cli/cli.py](_research/twitter-cli/twitter_cli/cli.py) `_get_client()`.

### 2.2 What is `ct0`?

In this codebase, `ct0` is treated as the **CSRF token** for authenticated web/API requests:

- Loaded from the browser cookie named `ct0`, or from `TWITTER_CT0`
- Sent as HTTP header **`X-Csrf-Token: <ct0>`** on verify and GraphQL/API calls
- Also included in the `Cookie` header (`ct0=…`)

Sources:

- [_research/twitter-cli/twitter_cli/auth.py](_research/twitter-cli/twitter_cli/auth.py) `verify_cookies()` headers
- [_research/twitter-cli/twitter_cli/client.py](_research/twitter-cli/twitter_cli/client.py) `_build_headers()` (`"X-Csrf-Token": self._ct0`)

There is no separate official X developer doc in this repo defining the cookie name; the **behavioral definition used by the project** is: session CSRF value mirrored into `X-Csrf-Token`, matching common browser CSRF patterns (header must match cookie).

### 2.3 What other cookies matter?

| Cookie / material | Role in twitter-cli | Source |
| --- | --- | --- |
| `auth_token` | Session identity; required with `ct0` | `auth.py` extraction / env |
| `ct0` | CSRF; required; copied to `X-Csrf-Token` | same + `client.py` |
| Full jar (`cookie_string`) | Preferred when browser-extracted — “richer browser context” / fingerprint | README Auth; `auth.py`; `client.py` Cookie header prefers `_cookie_string` |
| Other domain cookies (e.g. guest / personalization cookies if present in jar) | Forwarded wholesale when present; **not** individually validated by name in code | `_extract_cookies_from_jar` builds `all_cookies` for any Twitter-domain cookie |

Minimal mode (env-only) sends only:

`Cookie: auth_token=…; ct0=…`

Source: `client.py` `_build_headers` fallback string.

### 2.4 How requests are headered / “signed”

This is **not** OAuth 1.0a request signing. Authenticated calls use a **browser-like header set** plus cookies:

```text
Authorization: Bearer <hardcoded web client bearer>
Cookie: <full string or auth_token+ct0>
X-Csrf-Token: <ct0>
X-Twitter-Active-User: yes
X-Twitter-Auth-Type: OAuth2Session
X-Twitter-Client-Language: <locale>
User-Agent / Client Hints (sec-ch-ua*)
Origin / Referer: https://x.com
Sec-Fetch-* …
(+ for POST: Content-Type application/json, compose Referer)
(+ optional X-Client-Transaction-Id from xclienttransaction)
```

Sources:

- Bearer constant: [_research/twitter-cli/twitter_cli/constants.py](_research/twitter-cli/twitter_cli/constants.py) `BEARER_TOKEN` (public web-app style bearer string embedded in client)
- Headers: [_research/twitter-cli/twitter_cli/client.py](_research/twitter-cli/twitter_cli/client.py) `_build_headers()`
- TLS: `curl_cffi` session with Chrome impersonation (README + `client.py` comments around ClientTransaction init)
- Transaction ID: homepage + ondemand JS → `ClientTransaction.generate_transaction_id(method, path)` → `X-Client-Transaction-Id`

Cookie verification hits REST account endpoints with the same Bearer + Cookie + CSRF pattern:

- `https://api.x.com/1.1/account/verify_credentials.json`
- `https://x.com/i/api/1.1/account/settings.json`

Source: [_research/twitter-cli/twitter_cli/auth.py](_research/twitter-cli/twitter_cli/auth.py) `verify_cookies()`.

### 2.5 GraphQL vs official API

**Primary surface: unofficial web GraphQL**, not the documented developer X API v2 used by OAuth apps.

- Base URL pattern: `https://x.com/i/api/graphql/{queryId}/{OperationName}`
- GET builder encodes `variables` / `features` / optional `fieldToggles` as query params
- POST used for mutations (e.g. `CreateTweet`) and some reads (e.g. SearchTimeline comment in client)
- Query IDs: hardcoded `FALLBACK_QUERY_IDS`, refreshed from JS bundles and/or community OpenAPI JSON (`fa0311/twitter-openapi` placeholder config URL in `graphql.py`)

Sources: [_research/twitter-cli/twitter_cli/graphql.py](_research/twitter-cli/twitter_cli/graphql.py); [_research/twitter-cli/twitter_cli/client.py](_research/twitter-cli/twitter_cli/client.py) `_graphql_get` / `_graphql_post`; README troubleshooting “queryId rotate”.

**Also used (non-GraphQL web endpoints):**

- Media: `https://upload.twitter.com/i/media/upload.json` (INIT/APPEND/FINALIZE) with same cookie headers — [_research/twitter-cli/twitter_cli/client.py](_research/twitter-cli/twitter_cli/client.py) `upload_media`
- Some 1.1-style paths under `x.com/i/api/1.1/…` (e.g. friendships create, account multi list) — same file
- Verify credentials on `api.x.com` / `x.com/i/api` as above

So: **session cookies + public web bearer + CSRF**, calling **web GraphQL / upload endpoints** the site uses, rather than developer-portal OAuth against `api.x.com/2/...`.

---

## 3. Security / legal caveats (brief, factual)

**Security (from project behavior + general session risk):**

- `auth_token` + `ct0` are **full account session secrets**. Anyone with them can act as the logged-in user until cookies expire or are rotated (re-login). Env vars and browser DB extraction both concentrate that risk on the local machine.
- Browser extraction decrypts Chromium cookies (Keychain / DPAPI / keyring). Failure modes and workarounds are documented in README (`Unable to get key for cookie decryption`).
- The client embeds a **shared public Bearer** and spoofs TLS/UA/transaction headers to look like Chrome — useful for unofficial clients, also a detection surface if fingerprints drift (project’s own “Best Practices (Avoiding Bans)” section).

Sources: README Auth / Best Practices / Troubleshooting; `auth.py`; `constants.py`; `client.py`.

**Platform terms (official user / developer text):**

- X Terms (user-facing) state you may **not** access the Services other than through currently available **published interfaces**, and give scraping / working around technical limitations as examples of misuse.  
  Source: [https://x.com/en/tos](https://x.com/en/tos) (retrieved 2026-07-23; also mirrored in help/terms HTML snippets referencing the same rule).
- Developer Agreement restricts reverse engineering / deriving know-how underlying the X API, interfering with API features, and creating substitute products using Licensed Material; security clause requires protecting tokens/keys/passwords. Automated account actions are pointed at X Automation Rules.  
  Source: [https://developer.x.com/en/developer-terms/agreement](https://developer.x.com/en/developer-terms/agreement) (retrieved 2026-07-23).

**Implication for cookie/GraphQL clients (factual, not legal advice):** cookie auth against `x.com/i/api/graphql` is **outside** the documented developer OAuth product surface; it may conflict with “published interfaces only” / automation policies and carries **account lock / ban / ToS** risk. Official OAuth apps are the supported integration path when using developer credentials.

---

## 4. Comparison to melqtx/xeet (OAuth 1.0a developer keys)

| Dimension | twitter-cli (cookie) | xeet (OAuth 1.0a) |
| --- | --- | --- |
| Language | Python CLI | Go TUI (`bubbletea`) |
| Purpose | Broad read/write timeline tooling, agent-friendly YAML/JSON | Simple “pretty” compose box to post tweets (+ paste images) |
| Auth material | Browser cookies or `TWITTER_AUTH_TOKEN`/`TWITTER_CT0` | API Key, API Secret, Access Token, Access Token Secret from [developer.x.com](https://developer.x.com/) |
| Auth mechanism | Cookie + CSRF + public web Bearer; `X-Twitter-Auth-Type: OAuth2Session` | OAuth 1.0a via `github.com/dghubble/oauth1`; PIN flow or manual entry |
| API surface | Web GraphQL `x.com/i/api/graphql/...`, web upload `upload.twitter.com/i/media/...` | Official `POST https://api.x.com/2/tweets`; media `upload.twitter.com/1.1/media/upload.json`; verify `GET https://api.x.com/2/users/me` |
| Credential storage | Live browser DB / env (no encrypted app store in auth module) | `~/.xeet.yaml` with AES-256-GCM for secrets; `~/.xeet.key` |
| Scope of features | Feed, search, bookmarks, social graph, mutations | Primarily post (+ media) |

Sources:

- xeet README auth / X API Setup: [_research/xeet/README.md](_research/xeet/README.md)
- OAuth client: [_research/xeet/pkg/api/simple.go](_research/xeet/pkg/api/simple.go) (`oauth1.NewConfig`, `PostTweet` → `api.x.com/2/tweets`)
- Auth UX: [_research/xeet/cmd/auth.go](_research/xeet/cmd/auth.go)
- Config encryption claims: [_research/xeet/README.md](_research/xeet/README.md) “uh oh are my keys secured?”; [_research/xeet/pkg/config/config.go](_research/xeet/pkg/config/config.go)

**For a future “pretty Twitter TUI” (xeeting):**

- **Cookie path** (twitter-cli model): no developer portal; full read timeline + media GraphQL richness; higher ToS/ban risk; secrets = session cookies; brittle when query IDs / anti-bot change.
- **OAuth path** (xeet model): supported API; rate limits and paid tiers apply; posting is straightforward; reading a rich “for you” feed with inline media like the web may be limited or unavailable on free/basic official tiers compared to what the web GraphQL client exposes.

---

## 5. Key file map (twitter-cli)

| Path | Role |
| --- | --- |
| `twitter_cli/auth.py` | Env + browser cookie extraction, verify |
| `twitter_cli/constants.py` | Embedded Bearer, UA / Client Hints helpers |
| `twitter_cli/client.py` | GraphQL/REST client, headers, media upload, ClientTransaction |
| `twitter_cli/graphql.py` | Query IDs, URL builder, feature flags |
| `twitter_cli/cli.py` | Click CLI; constructs `TwitterClient` from cookies |
| `README.md` | Product/auth/anti-ban documentation |

---

## Sources checklist

- https://github.com/public-clis/twitter-cli (clone @ `7c634e0`)
- https://api.github.com/repos/public-clis/twitter-cli
- Local: `_research/twitter-cli/**` (especially `README.md`, `pyproject.toml`, `twitter_cli/auth.py`, `constants.py`, `client.py`, `graphql.py`, `cli.py`)
- https://github.com/melqtx/xeet (clone @ `25b61c8`)
- Local: `_research/xeet/README.md`, `pkg/api/simple.go`, `cmd/auth.go`, `pkg/config/config.go`
- https://x.com/en/tos
- https://developer.x.com/en/developer-terms/agreement
- https://developer.x.com/ (xeet’s documented credential source; OAuth 1.0a product docs linked from developer portal navigation)
