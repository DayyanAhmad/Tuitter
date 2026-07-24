# Final fix — Body link open error wording

**Status:** DONE  
**Branch:** `feat/body-hyperlinks`  
**Commit:** (see `git log -1` after `fix(ui): distinguish Body link open errors from Post URL`)

## What changed

Body link open failures (`runOpenBodyLink`) no longer reuse Post URL chrome/copy:

- Unavailable open → `URL action is unavailable` (not `Post URL action is unavailable`)
- Chrome prefix → `Could not open body link: …` when `urlErrBody` (Post URL path keeps `Could not use Post URL: …`)
- Async open failures from the `u` picker also set `urlActionedMsg.body` so chrome stays body-aware

## Tests

```
go test ./internal/ui/ ./... -count=1
```

Includes `TestUPickerUnavailableOpenShowsBodyLinkError`.
