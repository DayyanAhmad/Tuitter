# Task 03 Report — `u` link picker

**Status:** DONE  
**Branch:** `feat/body-hyperlinks` (not pushed)  
**Commit:** `4db9fa6` feat(ui): add u picker for body link targets

## TDD evidence

### RED (tests before implementation)

```
go test ./internal/ui/ -run 'TestUPicker|TestHelpMentionsU|TestOYStay' -count=1

--- FAIL: TestUPickerListsBodyLinks — picker View missing "1. kero.sh"
--- FAIL: TestUPickerEmptyWhenNoBodyLinks — empty picker should show No body links
--- FAIL: TestUPickerNumberOpensTarget — digit 1 returned no open action
--- FAIL: TestUPickerOmitsMediaTail — picker should list non-MediaTail link
--- FAIL: TestUPickerWorksOnDetailOriginal — Detail picker missing link
--- FAIL: TestHelpMentionsULinkPicker — Timeline help should mention u / body links
FAIL
```

(`TestOYStayPostPermalinkWithBodyLinks` already passed — `o`/`y` unchanged.)

### GREEN (after implementation)

```
go test ./internal/ui/ -run 'TestUPicker|TestHelpMentionsU|TestOYStay' -count=1
ok  	github.com/local/xeeting/internal/ui

go test ./... -count=1
ok  	github.com/local/xeeting/internal/app
ok  	github.com/local/xeeting/internal/kittyimg
ok  	github.com/local/xeeting/internal/session
ok  	github.com/local/xeeting/internal/ui
ok  	github.com/local/xeeting/internal/xclient
```

## What changed

### `internal/ui/link_picker.go`
- `pickableBodyLinks` — ordered non-MediaTail `Post.Links`.
- `linkPickerText` — overlay listing `N. display` or `No body links`.
- `runOpenBodyLink` — opens Target via existing `urlActions.open` (no permalink validation).

### `internal/ui/model.go`
- `linkPicker` state; `u` opens overlay on Timeline Focus / Detail original.
- Digits 1–9 open selected target; `esc`/`u` closes; help/`?` mentions `u`.
- `o`/`y` unchanged (Post permalink via `runURLAction`).

### `internal/ui/link_picker_test.go`
- Picker open, empty, open-by-number, MediaTail omit, Detail, help, `o`/`y` permalink.

## Acceptance criteria

| Criterion | Met |
| --- | --- |
| `u` lists body links for Focus/Detail original | ✅ |
| Number opens target via URL open helper | ✅ |
| Empty message when no body links | ✅ |
| Help mentions `u`; `o`/`y` stay permalink | ✅ |
| MediaTail omitted from picker | ✅ |
| Tests cover picker open, empty, open-by-number | ✅ |

## Out of scope (deferred)

- Copy-by-number from picker (optional in ticket; open-only shipped)
- Docs ADR (Task 04)

## Self-review

**Strengths**
- Reuses `urlActions.open` / `urlActionedMsg` path; permalink validation stays on `o`/`y` only.
- Same overlay chrome as help; Esc closes picker before leaving Detail.

**Concerns**
- No copy action in picker (ticket said “if straightforward”); open-only matches brief TDD list.
- Digits beyond listed links are ignored (no error); out-of-range is silent.
- Footer status line does not mention `u` (help/`?` does).

## Follow-ups

- Task 04: docs ADR for body links vs Post URL.
- Optional: copy digit / `y` while picker open.
