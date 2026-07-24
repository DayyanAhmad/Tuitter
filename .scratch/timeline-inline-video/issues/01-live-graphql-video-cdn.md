# 01 — Live GraphQL Video payload and CDN fetch

**Type:** research  
**Status:** resolved  
**Blocked by:** None — can start immediately.

## Question

Against primary sources and a real Session where available: does xeeting’s current HomeTimeline / TweetDetail GraphQL `features` map return full `legacy.extended_entities.media[].video_info.variants` (progressive MP4 + HLS), and do `video.twimg.com` MP4 URLs (and `pbs.twimg.com` posters) succeed with the same cookie-less GET style as today’s photo fetch — or do they need Session cookies / extra headers / feature flags such as `responsive_web_media_download_video_enabled`?

Record field paths, example shapes, and any `embeddable=false` cases observed.

## Comments

## Answer

**Yes — full variants on xeeting’s current features map; cookie-less CDN GETs work like photos.**

Live Session (2026-07-24): HomeTimeline + TweetDetail with only `responsive_web_graphql_timeline_navigation_enabled`, `longform_notetweets_consumption_enabled`, and `view_counts_everywhere_api_enabled` returned complete `legacy.extended_entities.media[].video_info.variants` (progressive `video/mp4` + HLS `application/x-mpegURL` for `video`; single `bitrate: 0` MP4 for `animated_gif`). Adding `responsive_web_media_download_video_enabled` was **not** required. Bare GETs to `pbs.twimg.com` posters and `video.twimg.com` MP4s returned 200 (Range 206 with `ftyp`) without Session cookies. No live `embeddable=false` in this feed; keep the archived official caveat for domain handling.

Research: [`docs/research-timeline-video-live-payload.md`](../../../docs/research-timeline-video-live-payload.md)
