# Research: Live GraphQL Video payload + CDN fetch (xeeting features)

**Date:** 2026-07-24  
**Question:** Against primary sources and a real Session: does xeeting’s current HomeTimeline / TweetDetail GraphQL `features` map return full `legacy.extended_entities.media[].video_info.variants` (progressive MP4 + HLS), and do `video.twimg.com` MP4 URLs (and `pbs.twimg.com` posters) succeed with the same cookie-less GET style as today’s photo fetch — or do they need Session cookies / extra headers / feature flags such as `responsive_web_media_download_video_enabled`?  
**Primary sources only:** this repo (`internal/xclient`, `internal/ui/fetch.go`), `_research/twitter-cli`, archived Twitter extended-entities docs (cited in prior research), **live Session probe** 2026-07-24.  
**Related notes:** [`research-twitter-video-in-tui.md`](research-twitter-video-in-tui.md) (payload path known; live completeness + CDN auth left open as §7 blockers 1–2).  
**Ticket:** [`.scratch/timeline-inline-video/issues/01-live-graphql-video-cdn.md`](../.scratch/timeline-inline-video/issues/01-live-graphql-video-cdn.md)

---

## 1. Executive verdict

| Question | Verdict | Evidence |
| --- | --- | --- |
| **xeeting’s minimal `features` map returns full `video_info.variants`?** | **Yes** | Live HomeTimeline + TweetDetail (HTTP 200) with the three flags from [`client.go`](../internal/xclient/client.go); every `video` / `animated_gif` seen had `video_info.variants` with progressive `video/mp4` and (for `video`) HLS `application/x-mpegURL`. |
| **Need `responsive_web_media_download_video_enabled` for variants?** | **No (for this Session)** | Same Session with that flag added still returns MP4+HLS; without the flag, variants were already present. Flag is in twitter-cli defaults ([`graphql.py`](_research/twitter-cli/twitter_cli/graphql.py)) but **not required** for downloadable variant URLs on live HomeTimeline/TweetDetail here. |
| **`pbs.twimg.com` posters cookie-less GET?** | **Yes** | Bare GET (no Cookie / CSRF / Referer) → HTTP 200 `image/jpeg`, same pattern as [`fetch.go`](../internal/ui/fetch.go). |
| **`video.twimg.com` MP4 cookie-less GET?** | **Yes** | Bare GET → HTTP 200 `video/mp4`; `Range: bytes=0-1023` → HTTP 206 with MP4 `ftyp` magic. Cookies / Referer+UA did not change status. |
| **`embeddable=false` observed live?** | **Not in this probe** | 0 cases on HomeTimeline / TweetDetail pages sampled; field absent, with `additional_media_info` usually `{monetizable: …}` only. Official archived caveat still stands (see §4). |

**Bottom line:** For Reader video work, **do not wait on new GraphQL feature flags or CDN cookie plumbing**. Parse `legacy.extended_entities.media[].video_info.variants`, pick highest-bitrate `video/mp4`, use `media_url_https` as poster via the existing photo GET style. Treat `embeddable=false` as a documented edge case still worth handling in domain code even though this Session’s feed did not hit it.

---

## 2. What xeeting sends today (repo primary source)

HomeTimeline and TweetDetail both marshal only:

```text
responsive_web_graphql_timeline_navigation_enabled: true
longform_notetweets_consumption_enabled:            true
view_counts_everywhere_api_enabled:                 true
```

Source: [`internal/xclient/client.go`](../internal/xclient/client.go) `homeTimelineURL` / `tweetDetailURL` (query IDs `HomeTimeline` `c-CzHF1LboFilMpsx4ZCrQ`, `TweetDetail` `xd_EMdYvB9hfZsZ6Idri0w`).

Photo bytes today: **bare HTTP GET** — no Session Cookie, no CSRF, no Referer — in [`internal/ui/fetch.go`](../internal/ui/fetch.go) `httpMediaFetcher.FetchPNG`.

Parser still discards non-photo media (`graphQLMedia` only keeps `type` + `media_url_https`; domain append only if `type == "photo"`). Live JSON already contains video; product code drops it before domain.

---

## 3. Live Session probe (2026-07-24)

**Method:** Load encrypted Session via `session.Load()` (`$XDG_CONFIG_HOME/xeeting/session.enc`). Authenticated GraphQL GETs with the same Bearer + `auth_token`/`ct0` headers as `setSessionHeaders`. Walk raw JSON for `legacy.extended_entities.media[]` where `type` ∈ `{video, animated_gif}`. CDN probes used URLs taken from that payload.

**Not committed:** raw GraphQL bodies (contain private Timeline content + user metadata). Summaries and redacted field shapes only.

### 3.1 HomeTimeline — xeeting `features` (no video-download flag)

| Metric | Result |
| --- | --- |
| HTTP | 200 |
| Body size | ~310 KiB |
| `video` / `animated_gif` media nodes | 18 |
| With `video_info` | **18 / 18** |
| Missing variants | **0** |
| Typical `video` variants | 1× HLS + 3–5× `video/mp4` (bitrates e.g. 256k / 832k / 2176k / … / up to ~25M) |
| Typical `animated_gif` | 1× `video/mp4` with `bitrate: 0` (no HLS) |
| `additional_media_info.embeddable` | **absent** on all 18 |
| `additional_media_info` shapes seen | `{monetizable}`, `{monetizable, source_user}`, or empty |

### 3.2 HomeTimeline — same map + `responsive_web_media_download_video_enabled: true`

| Metric | Result |
| --- | --- |
| HTTP | 200 |
| Video/GIF with full `video_info.variants` | Still present (16 nodes on that page) |
| Qualitative delta vs §3.1 | **No evidence** that the flag is what unlocks variants; xeeting’s map already had them. Different tweet mix between calls (Timeline churn), not a features-gated schema difference. |

### 3.3 TweetDetail — xeeting `features` (focal video Post)

| Metric | Result |
| --- | --- |
| HTTP | 200 |
| Focal + thread/reply video media | 17 nodes; **all** had `video_info.variants` (MP4 + HLS on `type: video`) |
| Focal field path | Same as Timeline: `…tweet_results.result.legacy.extended_entities.media[]` |

### 3.4 CDN fetch matrix (same bare style as photo fetch)

Target poster: `pbs.twimg.com/amplify_video_thumb/…/*.jpg`  
Target MP4: `video.twimg.com/amplify_video/…/vid/avc1/…/*.mp4`  
(from first HomeTimeline video under xeeting features)

| Request style | Poster (`pbs`) | MP4 (`video.twimg.com`) |
| --- | --- | --- |
| Bare GET (no Cookie / CSRF / Referer; Go default UA only — matches photo fetcher) | **200** `image/jpeg` | **200** `video/mp4` (~9.5 MiB Content-Length on sample) |
| + Session cookies + Referer `https://x.com/` + browser UA | 200 | 200 |
| Referer + UA only (no cookies) | 200 | 200 |
| Bare `Range: bytes=0-1023` | — | **206** `video/mp4`; body starts with MP4 `….ftyp` |

**Conclusion:** Progressive MP4 and poster URLs from GraphQL work **without** Session cookies or special media headers for this Session’s public amplify / tweet_video CDN objects. No first-party CDN programming guide was required; behavior matches empirical GET (same as photos).

**Note:** Current photo fetcher caps at **8 MiB** ([`fetch.go`](../internal/ui/fetch.go)). Live MP4s often exceed that — fine for external/`ffmpeg`/streaming URL use; do **not** feed full MP4 through `FetchPNG`.

---

## 4. Field paths and example shapes (live)

### 4.1 Path

```text
…tweet_results.result
  .legacy
    .extended_entities
      .media[]
        .type                     // "video" | "animated_gif" | "photo"
        .media_url_https          // poster / still on pbs.twimg.com
        .original_info.{width,height}
        .additional_media_info?   // often {monetizable}; may include source_user
        .video_info               // present for video / animated_gif in this probe
          .aspect_ratio           // [w, h]
          .duration_millis        // video; absent on animated_gif examples
          .variants[]
            .content_type         // "video/mp4" | "application/x-mpegURL"
            .bitrate              // on MP4; 0 for animated_gif MP4; often absent on HLS
            .url                  // video.twimg.com … .mp4 or .m3u8
```

Matches archived Twitter **Extended entities** dictionary and twitter-cli’s `_extract_media` ([`parser.py`](_research/twitter-cli/twitter_cli/parser.py)). Prior research: [`research-twitter-video-in-tui.md`](research-twitter-video-in-tui.md) §2.

### 4.2 Live `type: video` example (structure; URLs from Session Timeline)

```json
{
  "type": "video",
  "media_url_https": "https://pbs.twimg.com/amplify_video_thumb/…/img/….jpg",
  "original_info": { "width": 1276, "height": 720 },
  "additional_media_info": { "monetizable": false, "source_user": { "…" } },
  "video_info": {
    "aspect_ratio": [319, 180],
    "duration_millis": 55493,
    "variants": [
      {
        "content_type": "application/x-mpegURL",
        "url": "https://video.twimg.com/amplify_video/…/pl/….m3u8?tag=29&v=cfc"
      },
      {
        "bitrate": 256000,
        "content_type": "video/mp4",
        "url": "https://video.twimg.com/amplify_video/…/vid/avc1/478x270/….mp4?tag=29"
      },
      {
        "bitrate": 832000,
        "content_type": "video/mp4",
        "url": "https://video.twimg.com/amplify_video/…/vid/avc1/638x360/….mp4?tag=29"
      },
      {
        "bitrate": 2176000,
        "content_type": "video/mp4",
        "url": "https://video.twimg.com/amplify_video/…/vid/avc1/1276x720/….mp4?tag=29"
      }
    ]
  }
}
```

Hosts observed: posters `pbs.twimg.com` (`amplify_video_thumb`, `tweet_video_thumb`); streams `video.twimg.com` (`amplify_video/…/vid/…`, `amplify_video/…/pl/…`, `tweet_video/…`).

### 4.3 Live `type: animated_gif` example

```json
{
  "type": "animated_gif",
  "media_url_https": "https://pbs.twimg.com/tweet_video_thumb/….jpg",
  "video_info": {
    "aspect_ratio": [4, 3],
    "variants": [
      {
        "bitrate": 0,
        "content_type": "video/mp4",
        "url": "https://video.twimg.com/tweet_video/….mp4"
      }
    ]
  }
}
```

No `duration_millis`, no HLS, often no `additional_media_info`. Same selection rule as twitter-cli: take the MP4 even when `bitrate` is 0.

### 4.4 Fixture vs live (parser trap)

xeeting’s committed HomeTimeline fixture still has a **video without `video_info`** (thumbnail only) to prove the photo filter:

```json
{ "type": "video", "media_url_https": "https://pbs.twimg.com/skip-video.jpg" }
```

Source: [`internal/xclient/testdata/home_timeline.json`](../internal/xclient/testdata/home_timeline.json). That incomplete shape was **not** observed on live GraphQL under xeeting’s features in this probe; treat the fixture as synthetic for filter tests, not as evidence that live payloads omit variants.

---

## 5. `embeddable=false` / non-embeddable

| Source | Finding |
| --- | --- |
| **Live HomeTimeline + TweetDetail (this Session)** | **No** `additional_media_info.embeddable` key observed (neither `true` nor `false`). |
| **Archived first-party extended-entities docs** | When playback is limited to Twitter-owned platforms, `video_info` may be replaced / restricted via `additional_media_info` with `embeddable=false` — “Video content is made available only to Twitter official clients”. Cited in [`research-twitter-video-in-tui.md`](research-twitter-video-in-tui.md) §2.2 (Internet Archive snapshot of developer.twitter.com extended-entities dictionary). |
| **In-repo prototype fixture** | [`testdata/prototype-twittervideo/04-not-embeddable.json`](../testdata/prototype-twittervideo/04-not-embeddable.json) models `embeddable: false` (synthetic). |

**Decision for downstream tickets:** Keep an explicit skip / non-playable path for `embeddable=false`, but **do not block** Timeline video design on finding a live example in every Session.

---

## 6. Contrast: twitter-cli feature flag

twitter-cli’s default GraphQL features include:

```text
responsive_web_media_download_video_enabled: True
```

Source: [`_research/twitter-cli/twitter_cli/graphql.py`](_research/twitter-cli/twitter_cli/graphql.py) `_DEFAULT_FEATURES`. Comment there: missing features default to **False** on the server when omitted from the URL.

**Live finding:** Omitting that flag (xeeting’s three-flag map) still returned full progressive + HLS variants. Adding it did not unlock anything that was previously missing. Safe to leave xeeting’s map unchanged for video URL extraction; optional alignment with twitter-cli is not a prerequisite.

---

## 7. Implications for Timeline inline Video (wayfinder)

1. **Parser / domain:** Extend beyond photo-only; read `video_info.variants` + poster `media_url_https`. Do not put MP4 URLs into `MediaURLs` consumed by `FetchPNG`.
2. **CDN:** Poster and MP4 GETs can reuse cookie-less client style; Session cookies remain GraphQL-only.
3. **Features:** No need to add `responsive_web_media_download_video_enabled` solely to obtain variants (verified live).
4. **Size:** Prefer URL streaming / ffmpeg frame extract over downloading entire MP4 through the 8 MiB photo path.
5. **GIF:** Same MP4 variant path; product can treat as Video for silent preview (matches wayfinder Notes).
6. **Still handle** `embeddable=false` when it appears; not observed here.

---

## Sources checklist

### This repo
- [`internal/xclient/client.go`](../internal/xclient/client.go) — features maps, auth headers, photo-only parse
- [`internal/ui/fetch.go`](../internal/ui/fetch.go) — cookie-less media GET
- [`internal/xclient/testdata/home_timeline.json`](../internal/xclient/testdata/home_timeline.json) — synthetic video without `video_info`
- [`testdata/prototype-twittervideo/04-not-embeddable.json`](../testdata/prototype-twittervideo/04-not-embeddable.json)
- Prior research [`research-twitter-video-in-tui.md`](research-twitter-video-in-tui.md)

### `_research/`
- twitter-cli [`graphql.py`](_research/twitter-cli/twitter_cli/graphql.py) (`responsive_web_media_download_video_enabled`)
- twitter-cli [`parser.py`](_research/twitter-cli/twitter_cli/parser.py) (`video_info.variants` / MP4 bitrate pick)

### Live Session (2026-07-24)
- HomeTimeline / TweetDetail HTTP 200 with xeeting feature map; CDN bare GET / Range probes (summarized above; bodies not committed)

### First-party / archived
- Twitter Extended entities (archived) — embeddable caveat + variant dictionary shape, as already cited in [`research-twitter-video-in-tui.md`](research-twitter-video-in-tui.md) §2.2
