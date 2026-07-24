# Xeeting

A terminal Reader for browsing an X home Timeline with a high-polish TUI. The product name in UI chrome and the preferred CLI is **tuitter** (`go install ./cmd/tuitter`).

## Language

**Timeline**:
The ordered stream of posts the user is currently browsing in the TUI. In v1 this is the home timeline only.
_Avoid_: Feed (ambiguous), stream, home (use as a view name, not the domain object)

**Post**:
A single item in a Timeline — text, author, timestamps, engagement counts, and optional media.
_Avoid_: Tweet, xeet, status (except when quoting X’s own API names)

**Reader**:
The product mode for v1 — browse and inspect Posts in a Timeline; not a composer.
_Avoid_: Client (too vague), app

**Session**:
The user's logged-in X web identity, represented by browser cookies (`auth_token` plus `ct0`), used to call X's web GraphQL — not the official developer API.
_Avoid_: OAuth (official API keys), credentials (too vague), login

**ct0**:
X's CSRF cookie value for the Session; sent as the web request CSRF header when talking to GraphQL.
_Avoid_: CSRF token (generic), API key

**Like**:
A Session-backed favorite on a Post. In v1 the Reader can toggle Like/unlike; it does not create replies or new Posts.
_Avoid_: Favorite (except when quoting X’s API), heart, engagement (broader than Like)

**Focus**:
The single Post currently selected in the Timeline for keyboard actions (e.g. Like) and stronger visual highlight.
_Avoid_: Cursor, selection (ok informally), active tweet

**Detail**:
A single-Post view entered from the Timeline. Shows that Post’s Media carousel (cycle images) and a flat list of replies underneath (text-only; photo-count marker when a reply has Media).
_Avoid_: Thread (as the domain noun), modal, expand

**Media**:
An attached still (photo or Video/GIF poster) on a Post. Crisp inline Media uses Kitty unicode placeholders in the Reader grid for every visible Timeline Post that has Media (first item in source order); Detail can cycle that Post’s Media.
_Avoid_: Attachment, photo, graphic (except when quoting protocols)

**Video**:
Playable Media with a progressive MP4 (`MediaPlayURLs`). Idle Timeline/Detail show the poster still plus a ▶ mark; Focus starts a silent in-thumb preview (Kitty frame retransmit). X `animated_gif` is treated as Video for preview.
_Avoid_: GIF (as a separate product noun), movie, clip (ok informally)

**Session store**:
The local encrypted copy of Session cookies on the user's machine, created from a one-time import and reused on later launches.
_Avoid_: Config (too vague), keychain (unless we actually use the OS keychain), env

**Post URL**:
The canonical https link to a Post on x.com. In v1 the Reader can open it in the browser and/or copy it from Focus.
_Avoid_: Permalink, status link, tweet URL

**Session expiry**:
When X rejects the Session (cookies dead or unauthorized). v1 stops with a clear error and requires a fresh import into the Session store — it does not keep a silently stale Timeline.
_Avoid_: Logout, revoke, soft fail
