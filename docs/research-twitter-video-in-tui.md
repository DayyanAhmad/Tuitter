# Research: X/Twitter video in a Go terminal TUI (tuitter / xeeting)

**Date:** 2026-07-24  
**Question:** Can this Reader fetch video from Posts and somehow use/play it in a terminal TUI?  
**Primary sources only:** this repo, `_research/` clones, archived first-party X/Twitter developer docs, Kitty/Ghostty specs, player man pages / upstream docs, IETF HLS.  
**Local clones:** `_research/twitter-cli` @ `7c634e0d396b1e7af9f63315b414925fe4f29ae7`, `_research/xeet` @ `25b61c8d1cba3d5150de3104293b6c8aafa1fff9`  
**Related notes:** [`research-twitter-cli-cookie-auth.md`](research-twitter-cli-cookie-auth.md), [`research-xeet-ghosttylib.md`](research-xeet-ghosttylib.md)

---

## 1. Executive verdict

| Capability | Verdict | One-line why |
| --- | --- | --- |
| **Extract video URLs from X tweet payloads** | **Yes** | Web GraphQL `legacy.extended_entities.media[]` carries `type: video` / `animated_gif` plus `video_info.variants` (MP4 + HLS). Same shape as documented in Twitter’s extended-entities dictionary. |
| **This repo already surfaces video** | **No** | Parser keeps only `type == "photo"`; domain `MediaURLs` is photo-only; UI/fetcher is PNG-for-Kitty. Specs/ADRs explicitly defer video/GIF. |
| **Use / play somehow in a Go TUI** | **Partial — yes, with external tools or still frames** | Practical path: pick highest-bitrate MP4 → open with `mpv`/`ffplay`/`xdg-open`, or ffmpeg still → existing Kitty path. True in-TUI video is possible via mpv `vo=kitty` / Kitty animation frames, but fights Bubble Tea redraw and is a hard product spike. |

**Bottom line:** The GraphQL Timeline already *can* expose playable progressive MP4 URLs (and HLS). xeeting currently **throws video away**. A useful Reader path exists without inventing a terminal video player: **poster thumb via Kitty + key to hand off MP4 to an external player** (Bubble Tea `ExecProcess`), with optional ffmpeg still / Kitty animation as polish spikes.

---

## 2. What X tweet payloads expose for video

### 2.1 Field path (web GraphQL / “legacy” tweet shape)

Same nesting used by this repo and by twitter-cli:

```text
…tweet_results.result
  .legacy
    .extended_entities
      .media[]
        .type                  // "photo" | "video" | "animated_gif"
        .media_url_https       // for video: still/poster on pbs.twimg.com
        .original_info         // width / height (twitter-cli reads these)
        .video_info            // present for video / animated_gif
          .aspect_ratio        // [w, h]  (official examples)
          .duration_millis     // video only in official examples
          .variants[]
            .content_type      // "video/mp4" | "application/x-mpegURL"
            .bitrate           // on MP4 variants; often absent on HLS
            .url               // video.twimg.com … .mp4 or .m3u8
```

| Claim | Source |
| --- | --- |
| Media lives under `legacy.extended_entities.media` | xeeting `graphQLTweet` / `graphQLMedia` in [`internal/xclient/client.go`](../internal/xclient/client.go); twitter-cli `_extract_media` in [`_research/twitter-cli/twitter_cli/parser.py`](_research/twitter-cli/twitter_cli/parser.py) |
| Types include `photo`, `video`, `animated_gif` | twitter-cli `TweetMedia.type` comment [`models.py`](_research/twitter-cli/twitter_cli/models.py); official extended-entities examples (archived) |
| Video/GIF attach `video_info.variants` with MP4 + HLS | Official example JSON in archived [Extended entities object](https://web.archive.org/web/20201112000000id_/https://developer.twitter.com/en/docs/twitter-api/v1/data-dictionary/object-model/extended-entities); twitter-cli fixture + unit test |

### 2.2 Official extended-entities example (first-party, archived)

Twitter’s **Extended entities** data-dictionary page documents `video_info` with:

- `aspect_ratio`, `duration_millis`
- Multiple `video/mp4` variants with **different `bitrate`s** and progressive URLs on **`https://video.twimg.com/ext_tw_video/.../pu/vid/.../*.mp4`**
- One HLS playlist variant: `content_type: "application/x-mpegURL"`, URL `…/pu/pl/….m3u8`

Source (Internet Archive id_ snapshot of first-party docs, 2020-11-12):  
https://web.archive.org/web/20201112000000id_/https://developer.twitter.com/en/docs/twitter-api/v1/data-dictionary/object-model/extended-entities  

(Live `developer.x.com` entity pages retrieved 2026-07-24 were SPA shells without the dictionary body in the HTML; the archive snapshot is the readable first-party text.)

**Advertiser / non-embeddable caveat (same official page):** when playback is limited to Twitter-owned platforms, `video_info` may be replaced by `additional_media_info` with `embeddable=false`; then “Video content is made available only to Twitter official clients”. Non-official clients may not get usable progressive URLs for those Posts.

### 2.3 HLS vs MP4

| Variant | `content_type` | Role |
| --- | --- | --- |
| Progressive | `video/mp4` | Direct file URL; pick by `bitrate` |
| Adaptive | `application/x-mpegURL` | HLS playlist (`.m3u8`); see [RFC 8216](https://datatracker.ietf.org/doc/html/rfc8216) (HTTP Live Streaming) |

twitter-cli **ignores HLS** and keeps only `video/mp4`, sorting by `bitrate` descending and taking the first.

Sources: [`parser.py`](_research/twitter-cli/twitter_cli/parser.py) lines ~78–88; [`tests/test_client.py`](_research/twitter-cli/tests/test_client.py) `test_video_picks_highest_bitrate` (explicitly includes an `application/x-mpegURL` entry that must **not** win).

### 2.4 Fixture shapes in-tree / in clones

**xeeting home Timeline fixture** includes a video item but **without** `video_info` (thumbnail URL only) — used to prove the photo filter:

```json
{ "type": "video", "media_url_https": "https://pbs.twimg.com/skip-video.jpg" }
```

Source: [`internal/xclient/testdata/home_timeline.json`](../internal/xclient/testdata/home_timeline.json). Expected MediaURLs are only the two photos (`client_test.go`).

**twitter-cli search fixture** (synthetic but mirrors GraphQL nesting):

```json
"type": "video",
"media_url_https": "https://pbs.twimg.com/thumb.jpg",
"video_info": {
  "variants": [
    { "content_type": "video/mp4", "bitrate": 832000, "url": "https://video-low.mp4" },
    { "content_type": "video/mp4", "bitrate": 2176000, "url": "https://video-high.mp4" }
  ]
}
```

Source: [`_research/twitter-cli/tests/fixtures/search_timeline.json`](_research/twitter-cli/tests/fixtures/search_timeline.json); assertion in `test_parser_fixtures.py` that `media[0].url == "https://video-high.mp4"`.

**animated_gif:** same `video_info.variants` path; MP4 may have `bitrate: 0`. twitter-cli still selects that MP4 URL. Source: `test_animated_gif` in [`test_client.py`](_research/twitter-cli/tests/test_client.py).

### 2.5 Auth / cookies to *download* media

| Layer | What auth is used | Source |
| --- | --- | --- |
| GraphQL Timeline / TweetDetail | `auth_token` + `ct0` cookies, `X-Csrf-Token`, public web Bearer | xeeting [`setSessionHeaders`](../internal/xclient/client.go); twitter-cli `client.py` / prior cookie-auth research |
| Photo bytes today in xeeting | **Bare HTTP GET** — no Cookie / CSRF on media URL | [`internal/ui/fetch.go`](../internal/ui/fetch.go) `httpMediaFetcher.FetchPNG` |
| Video CDN (`video.twimg.com`) | **Not documented** in first-party CDN docs found in this pass; **not exercised** by twitter-cli (it prints URLs, does not download video) | No download helper in `_research/twitter-cli`; no first-party “video CDN auth” doc located (developer.x.com media pages were SPA shells) |

**Unknown (spike):** whether progressive MP4 URLs from GraphQL work with cookie-less GET (like photos often do), need `Referer`/`User-Agent`, or need session cookies. Feature flag `responsive_web_media_download_video_enabled: True` appears in twitter-cli’s default GraphQL features ([`graphql.py`](_research/twitter-cli/twitter_cli/graphql.py)) — presence implies the web client cares about download enablement, not how CDN auth works.

xeeting’s home/TweetDetail feature maps currently send only `responsive_web_graphql_timeline_navigation_enabled` ([`client.go`](../internal/xclient/client.go)); whether omitting video-download flags strips `video_info` from live payloads is **unverified**.

---

## 3. What this repo currently does with media

| Layer | Behavior | Source |
| --- | --- | --- |
| Domain | `MediaURLs []string` — comment: “photo URLs in source order” | [`internal/domain/post.go`](../internal/domain/post.go) |
| GraphQL parse | Unmarshals `type` + `media_url_https` only; **appends only if `type == "photo"`** | [`internal/xclient/client.go`](../internal/xclient/client.go) `graphQLMedia`, `(*graphQLTweet).post` |
| Fixtures | Video entry present to be **skipped** | `home_timeline.json` + `client_test.go` |
| Fetch | Download → `image.Decode` (jpeg/gif/png) → PNG bytes; **8 MiB** cap | [`internal/ui/fetch.go`](../internal/ui/fetch.go) |
| Render | Kitty unicode placeholders (`U=1`) via `internal/kittyimg` | [`media_render.go`](../internal/ui/media_render.go), ADR 0011 |
| Product policy | Video / GIF deferred; Media glossary = image | [`CONTEXT.md`](../CONTEXT.md); ADR [`0006-first-image-only.md`](adr/0006-first-image-only.md); specs `2026-07-23-xeeting-v1-design.md`, `2026-07-24-posts-with-media-design.md` |
| Escape hatch already | `o` opens Post URL via `xdg-open` | [`url_actions.go`](../internal/ui/url_actions.go); ADR 0008 |

So: **payload path exists in GraphQL JSON; product code discards it before the domain model.**

---

## 4. Comparable tools (`_research/`)

### 4.1 twitter-cli (cookie GraphQL CLI)

| Topic | Finding | Source |
| --- | --- | --- |
| Extracts video/GIF | Yes — highest-bitrate MP4 URL into `TweetMedia.url` | `parser.py` `_extract_media` |
| Plays / downloads video | **No** — detail formatter prints `📹 video: <url>` as text | `formatter.py` `print_tweet_detail` |
| Search “Videos” tab | Product filter only (`SEARCH_PRODUCTS`, `filter:videos`) | `cli.py`, `search.py`, README |
| Upload video | Explicitly **not** supported (“Images only — video/GIF animation upload not yet supported”) | `SKILL.md` |
| GraphQL feature | `responsive_web_media_download_video_enabled: True` | `graphql.py` |

**Takeaway:** Closest primary-source algorithm for “get a playable URL” is twitter-cli’s MP4 bitrate sort — not a TUI player.

### 4.2 xeet (OAuth compose TUI)

| Topic | Finding | Source |
| --- | --- | --- |
| Timeline / media consume | None | Prior research + `_research/xeet` |
| Images | Clipboard paste → upload only; View shows `[image1.jpg]` text | `cmd/root.go`, `pkg/api/simple.go` |
| Video | No read path | — |

### 4.3 First-party X media CDN docs

No dedicated public “how to download from `video.twimg.com`” developer CDN guide was found in this pass. The usable first-party material is the **extended-entities** dictionary (URLs appear as opaque HTTPS strings on `video.twimg.com` / posters on `pbs.twimg.com`).

---

## 5. Feasible “use it somehow” paths (ranked for a Go Bubble Tea TUI)

Ranked by practicality given **existing** stack (Charm Bubble Tea, Kitty placeholders on Ghostty, `xdg-open` for Post URLs).

| Rank | Path | What it gives | Primary-source hooks | Fit for xeeting |
| --- | --- | --- | --- | --- |
| **1** | **Parse variants → pick max-bitrate MP4 → open external player** (`mpv`, `ffplay`, or `xdg-open` on the URL/file) | Real A/V playback outside the TUI | mpv(1) accepts `[url\|path/]filename`; ffplay(1) “Simple media player”; Bubble Tea [`ExecProcess`](https://pkg.go.dev/github.com/charmbracelet/bubbletea@v1.2.4) “pausing the Program while the command is running” (`exec.go` in module cache); existing `xdg-open` pattern in `url_actions.go` | **Best first product spike** — mirrors ADR 0008 “outgrow the TUI” |
| **2** | **Poster / still in TUI** — use `media_url_https` (or ffmpeg first frame) through existing Kitty pipeline | Visual “this Post has video” without playback | Official examples show poster `media_url_https` on `pbs.twimg.com` for video entities; ffmpeg(1) `-ss` seek + `-frames[:stream_specifier]` to stop after N frames; xeeting already Kitty-renders PNG | Reuses `kittyimg` / prefetch; needs domain type flag so MP4 isn’t fed to `image.Decode` |
| **3** | **External mpv with terminal VO inside the same terminal** (`--vo=kitty`, `--vo=tct` half-blocks, `--vo=sixel`, `--vo=caca`) | Playback without leaving the terminal host | mpv(1) documents `kitty` (“Graphical output … kitty graphics protocol”), `tct` (“half-blocks”), `sixel`, `caca`; notes TCT/Sixel are **not synchronized** with other terminal output — recommends `--no-terminal` / `--really-quiet` | Conflicts with Bubble Tea’s own redraw / Kitty placeholders unless Program is suspended via `ExecProcess` |
| **4** | **Kitty animation protocol** — ffmpeg extract frames → Kitty `a=f` / `a=a` | In-terminal silent/looping preview | [Kitty graphics protocol — Animation](https://sw.kovidgoyal.net/kitty/graphics-protocol/) (since 0.20.0); Ghostty README claims Kitty graphics / image protocol support ([ghostty-org/ghostty README](https://raw.githubusercontent.com/ghostty-org/ghostty/main/README.md)) | Heavy; xeeting today uses **static** `a=t` + `U=1` placeholders only (`internal/kittyimg`); animation + Bubble Tea grid is unproven here |
| **5** | **HLS (`m3u8`) path** | Adaptive streaming | RFC 8216; mpv/ffmpeg generally consume HLS URLs | Unnecessary if progressive MP4 exists; more moving parts for a Reader |
| **6** | **ASCII / half-block DIY** without mpv | Low-fidelity preview | mpv `tct` half-blocks is the first-party tool behavior; ADR 0004 already mentions half-block fallback for non-Kitty hosts | Inferior to Kitty still + external play on Ghostty target |

**Not found as first-party “X ships a TUI video API”.** Playback is always “URL → local tooling / terminal graphics protocols.”

---

## 6. Legal / ToS (primary text only — no editorializing)

Quoted/paraphrased only from sources already retrieved as official text:

| Source | Stated constraint (as captured in-repo research) |
| --- | --- |
| [https://x.com/en/tos](https://x.com/en/tos) (retrieved 2026-07-23 per cookie-auth research) | May **not** access the Services other than through currently available **published interfaces**; scraping / working around technical limitations listed as misuse examples |
| [https://developer.x.com/en/developer-terms/agreement](https://developer.x.com/en/developer-terms/agreement) (same) | Restricts reverse engineering / deriving know-how underlying the X API, interfering with API features, creating substitute products using Licensed Material; protect tokens/keys/passwords; automation pointed at X Automation Rules |
| Archived extended-entities docs | When `embeddable=false`, video “made available only to Twitter official clients” |

Full write-up of cookie/GraphQL vs published-interface tension: [`research-twitter-cli-cookie-auth.md`](research-twitter-cli-cookie-auth.md) §3. Product already accepts Session-cookie GraphQL risk in ADR [`0002-session-cookie-auth.md`](adr/0002-session-cookie-auth.md).

**robots.txt:** live `https://x.com/robots.txt` returned **403** to this session’s fetch tools; no robots claims recorded here.

---

## 7. Blockers / unknowns

1. **Live GraphQL completeness:** Does xeeting’s minimal `features` map still return full `video_info.variants`, or does the web client require flags like `responsive_web_media_download_video_enabled`?
2. **CDN GET auth:** Do `video.twimg.com` MP4 URLs work cookie-less (like current photo GETs), or fail without browser-like headers/cookies?
3. **Non-embeddable / ads:** Official `additional_media_info.embeddable=false` case may yield no usable third-party stream.
4. **Size limits:** Current fetcher 8 MiB is photo-sized; video MP4s often exceed that — external player streaming URL avoids local cap.
5. **GIF vs video UX:** `animated_gif` is MP4 under the hood in payloads; product decision whether to treat as silent loop (Kitty animation) vs “video”.
6. **In-TUI playback vs Charm:** mpv Kitty VO and Kitty frame animation both need exclusive terminal control or careful suspend — not drop-in beside unicode-placeholder Timeline images.
7. **No first-party CDN programming guide** found; rely on payload URLs + empirical download spike.

---

## 8. Recommended prototype spike

**Goal:** Prove extract → open, without redesigning Timeline layout.

1. **Extend GraphQL structs** with `video_info.variants` (and keep `media_url_https` as poster). Do **not** put MP4 URLs into `MediaURLs` as-is (that would break `image.Decode`).
2. **Unit-test** against a fixture copied from twitter-cli’s video shape + xeeting’s skip-video case; assert highest MP4 bitrate wins and HLS is skipped (match twitter-cli).
3. **Optional:** set twitter-cli-equivalent feature flags on HomeTimeline/TweetDetail and compare one live Session response (manual, not committed).
4. **Download probe (manual):** `curl -I` / GET one live MP4 URL with and without Session cookies; record status only.
5. **TUI action spike:** on Focus/Detail, if Post has video URL → `tea.ExecProcess(exec.Command("mpv", "--no-terminal", url), …)` **or** `xdg-open` URL; show toast on missing `mpv`.
6. **Poster polish (optional same spike):** Kitty-render `media_url_https` for video Posts with a text badge (`video`), using existing placeholder path.

**Success criteria:** Focused video Post opens audible/visual playback in an external player from a GraphQL-derived MP4 URL; Timeline still never feeds video bytes into the photo decoder.

**Out of spike:** Kitty frame animation, HLS, half-block DIY, changing ADR 0006 product scope beyond a hidden/experimental key.

---

## Sources checklist

### This repo
- [`CONTEXT.md`](../CONTEXT.md)
- [`internal/domain/post.go`](../internal/domain/post.go)
- [`internal/xclient/client.go`](../internal/xclient/client.go), [`testdata/home_timeline.json`](../internal/xclient/testdata/home_timeline.json), `client_test.go`
- [`internal/ui/fetch.go`](../internal/ui/fetch.go), [`media_render.go`](../internal/ui/media_render.go), [`url_actions.go`](../internal/ui/url_actions.go), [`internal/kittyimg/`](../internal/kittyimg/)
- ADRs 0002, 0004, 0006, 0008, 0011; specs under `docs/superpowers/specs/`

### `_research/`
- twitter-cli: `parser.py`, `models.py`, `formatter.py`, `graphql.py`, `tests/test_client.py`, `tests/fixtures/search_timeline.json`, `SKILL.md`, `README.md`
- xeet: compose/upload only (`cmd/root.go`, `pkg/api/simple.go`) — no video read path

### First-party / standards
- Twitter Extended entities (archived): https://web.archive.org/web/20201112000000id_/https://developer.twitter.com/en/docs/twitter-api/v1/data-dictionary/object-model/extended-entities
- HLS: https://datatracker.ietf.org/doc/html/rfc8216
- Kitty graphics protocol (animation): https://sw.kovidgoyal.net/kitty/graphics-protocol/
- Ghostty README (Kitty graphics support): https://raw.githubusercontent.com/ghostty-org/ghostty/main/README.md
- mpv(1) video outputs: `caca`, `tct` (half-blocks), `kitty`, `sixel` (local man page)
- ffmpeg(1): `-ss`, `-frames[:stream_specifier]`
- ffplay(1): synopsis / description
- Bubble Tea v1.2.4 `ExecProcess` (`github.com/charmbracelet/bubbletea@v1.2.4/exec.go`) — matches `go.mod`
- X ToS / Developer Agreement URLs as cited in [`research-twitter-cli-cookie-auth.md`](research-twitter-cli-cookie-auth.md)
