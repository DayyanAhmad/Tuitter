# 03 — Inline Timeline preview prototype verdict

**Type:** prototype  
**Status:** resolved  
**Claimed by:** DayyanAhmad  
**Blocked by:** None — can start immediately.

## Question

Using the Timeline-shaped prototype (`go run ./cmd/xeeting-timeline-videospike`, Focus-inline variant), does **silent Kitty frame preview inside the card thumb** feel right for tuitter — idle poster + ▶ mark, Focus plays in-place, leave Focus restores poster — or what must change before we lock the design?

Link any revised prototype branch/path as an asset. Capture the human verdict in the Answer.

## Answer

**Yes — silent in-thumb Kitty frame preview is the right behavior.** Prototype chrome must match the real Reader Timeline (`postView` / side-by-side 24×8 thumb, caret, `Like N · Reply N`, quiet `▶` overlay like `+N`) — not a separate yellow-badge UI. Restyled spike accepted (“looks good”); proceed to implement fetch-from-X + show in Reader.

Asset: `cmd/xeeting-timeline-videospike`, `internal/prototype/timelinevideo/` (Reader-chrome restyle).

## Comments

- Claimed for wayfinder session. Standing prefs already lock Focus-only + silent in-thumb; this ticket is the feel verdict on the existing spike.
- User: likes inline preview; dislikes prototype UI — wants Reader Timeline chrome.
- Restyled spike to mirror postView / timelineMediaCard (24×8 thumb, caret, Like/Reply, ▶ overlay like +N). Re-run for verdict.
- User: “looks good. Lets start actually to make this a feature.”
