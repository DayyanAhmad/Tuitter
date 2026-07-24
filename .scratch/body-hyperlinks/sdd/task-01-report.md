# Task 01 Report — Entity links + display substitution

**Status:** DONE  
**Branch:** `feat/body-hyperlinks` (not pushed)  
**Commit:** `70bf4d9` feat: substitute entity display URLs in post bodies  
(hash may shift if report is amended; trust `git log -1` on the branch)

## TDD evidence

### RED (tests before implementation)

```
go test ./internal/xclient/ -run 'TestLoadHomeTimelineMapsURLEntities' -count=1

# github.com/local/xeeting/internal/xclient [github.com/local/xeeting/internal/xclient.test]
internal/xclient/client_test.go:118:16: linked.Links undefined (type domain.Post has no field or method Links)
...
FAIL	github.com/local/xeeting/internal/xclient [build failed]

go test ./internal/ui/ -run 'TestTimelineBodySubstitutes|TestTimelineOmitsMediaTail|TestDetailAndReplyBodies' -count=1

# github.com/local/xeeting/internal/ui [github.com/local/xeeting/internal/ui.test]
internal/ui/body_links_test.go:23:19: undefined: domain.BodyLink
internal/ui/body_links_test.go:41:12: undefined: linkStyle
...
FAIL	github.com/local/xeeting/internal/ui [build failed]
```

### GREEN (after implementation)

```
go test ./internal/xclient/ -run 'TestLoadHomeTimelineMapsURLEntities' -count=1
ok  	github.com/local/xeeting/internal/xclient

go test ./internal/ui/ -run 'TestTimelineBodySubstitutes|TestTimelineOmitsMediaTail|TestDetailAndReplyBodies' -count=1
ok  	github.com/local/xeeting/internal/ui

go test ./... -count=1
ok  	github.com/local/xeeting/internal/app
ok  	github.com/local/xeeting/internal/kittyimg
ok  	github.com/local/xeeting/internal/session
ok  	github.com/local/xeeting/internal/ui
ok  	github.com/local/xeeting/internal/xclient
```

## What changed

### `internal/domain/post.go`
- Added `BodyLink` (URL/Display/Target/Start/End/MediaTail) and `Post.Links`.

### `internal/xclient/client.go` + `testdata/home_timeline_with_urls.json`
- Parse `legacy.entities.urls` and media `url` from `extended_entities`.
- Map entities → `Post.Links`; mark MediaTail when short URL matches media or last entity looks like a photo card.
- Skip entity mapping when `note_tweet` replaced `full_text` (indices would be wrong).

### `internal/ui/body_render.go` + `model.go` + `media_render.go`
- Shared `styledPostBody` / `applyBodyLinks`: UTF-16 span substitute → `display_url`, `linkStyle` (blue + underline), omit MediaTail when Media shown.
- Timeline `postBody`, wide `timelineMediaCard`, Detail original, and reply rows all use that path.
- No OSC 8, no `u` picker.

### Tests
- xclient fixture: entities → link fields + MediaTail.
- UI View: display substitution + style; media-tail omit; Detail + reply shared path.

## Acceptance criteria

| Criterion | Met |
| --- | --- |
| X client maps entities.urls onto Post | ✅ |
| Bodies substitute display labels for t.co | ✅ |
| Link styling distinct from body text | ✅ |
| Media-card trailing URL omitted when Media shown | ✅ |
| Timeline + Detail + reply rows share body path | ✅ |
| Fixture + View tests cover substitution and omit | ✅ |
| No OSC 8 / no `u` picker | ✅ |

## Out of scope (deferred)

- OSC 8 clickable hyperlinks
- `u` picker
- Docs ADR / help text

## Self-review

**Strengths**
- Clear domain shape ready for later OSC/`u` (Target kept).
- Shared render path avoids Timeline/Detail/reply drift.

**Concerns**
- Media-only t.co that appears solely under `extended_entities.media` (not also in `entities.urls`) is not yet added as an omit span — common when the media short URL is duplicated in both; edge case if only on media.
- Entity indices skipped entirely when note_tweet overrides text; note_tweet `entity_set` not mapped yet.

## Follow-ups

- Task 02+: OSC 8 wrapper around styled labels.
- Task later: `u` picker using `Post.Links` targets.
