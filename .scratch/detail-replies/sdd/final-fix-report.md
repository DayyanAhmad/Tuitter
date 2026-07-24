# Detail-replies — final spec review fixes

**Date:** 2026-07-24  
**Branch:** main (local, not pushed)

## Findings addressed

### 1. Ancestors appear as Detail replies

**Problem:** `tweetDetailResponse.page(focalTweetID)` appended every non-focal tweet. When Detail opened on a reply, conversation ancestors above the focal tweet were included as replies.

**Fix:** Walk tweets in instruction/entry order; skip until the focal tweet is seen, then append subsequent tweets (still skip focal if it reappears). If the focal tweet never appears in the payload, fall back to the prior “all non-focal” behavior so root fixtures keep working.

**Tests / fixtures:**
- Added `testdata/tweet_detail_with_ancestor.json` — ancestor 99, focal 100, reply 101.
- Added `TestLoadTweetRepliesExcludesConversationAncestors` — `LoadTweetReplies(..., "100", "")` returns only 101.

## Verification

```
go test ./internal/xclient/ ./...
ok  github.com/local/xeeting/internal/xclient  0.023s
ok  github.com/local/xeeting/internal/app      0.015s
ok  github.com/local/xeeting/internal/ui       0.106s
```
