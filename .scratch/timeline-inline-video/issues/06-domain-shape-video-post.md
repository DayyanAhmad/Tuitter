# 06 — Domain shape for Video on Post

**Type:** grilling  
**Status:** open  
**Blocked by:** 01

## Question

How should `domain.Post` (and parser output) represent Video without breaking photo `MediaURLs` / `FetchPNG` — e.g. structured Media items with kind/poster/play URL, parallel fields, GIF folded into Video — given live payload facts from [Live GraphQL Video payload and CDN fetch](01-live-graphql-video-cdn.md) and the standing preference that Media is the umbrella and Video is a kind?

Update `CONTEXT.md` only when this ticket resolves (domain-modeling).

## Comments
