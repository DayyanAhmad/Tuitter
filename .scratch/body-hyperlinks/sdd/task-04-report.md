# Task 04 Report — Docs / ADR polish

**Status:** DONE  
**Branch:** `feat/body-hyperlinks` (not pushed)  
**Commit:** `47b087f` docs: ADR and glossary for body hyperlinks  
(hash may shift if report is amended; trust `git log -1` on the branch)

## TDD evidence

n/a — docs only; no behavior change.

## What changed

### `docs/adr/0016-body-hyperlinks.md`
- Short ADR: entity-backed body links, `display_url` + OSC 8, `u` picker, `o`/`y` = Post URL (ADR 0008), entities only, media-tail omit.

### `CONTEXT.md`
- Clarified **Post URL** as `o`/`y` permalink only (not in-body).
- Added **Body link** glossary entry (display label + expanded target; OSC 8; `u`).

## Acceptance criteria

| Criterion | Met |
| --- | --- |
| ADR after highest existing (0016) | ✅ |
| Covers entities, display_url, OSC 8, `u`, `o`/`y`, entities-only, media-tail | ✅ |
| CONTEXT distinguishes body links vs Post URL | ✅ |
| No code behavior changes | ✅ |

## Self-review

**Strengths**
- Matches existing short ADR voice; points at ADR 0008 for permalink keys.

**Concerns**
- None for docs scope.

## Follow-ups

- None for this ticket.
