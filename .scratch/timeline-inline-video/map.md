# Timeline inline Video — wayfinder map

**Label:** `wayfinder:map`  
**Effort:** `.scratch/timeline-inline-video/`

## Destination

A grilled **design package** (design doc under `docs/superpowers/specs/` + ADR updates including Media/Video glossary in `CONTEXT.md` and a supersession/amendment of ADR 0006) that locks how **silent, Focus-activated, in-card Video preview** works on Timeline and Detail — ready to hand to an implementation plan. **Not** the implementation itself.

## Notes

**Domain / product:** tuitter Reader (Go, Bubble Tea, Kitty U=1 under Ghostty). Glossary today: Media = image; this effort extends Media.

**Standing preferences (charting grill):**

- Activation: **Focus only** (no mouse hover in this design)
- Timeline idle: **poster** + clear playable Video mark
- Timeline active: **silent** preview **inside the same thumb** (no fullscreen, no `ExecProcess`/`mpv` TTY takeover)
- Detail: larger poster + **same silent preview** while on that Media slot; `n`/`p` cycles attachments
- `animated_gif` treated like **Video** for this slice
- Timeline thumb rule: **first Media in source order** (not “prefer Video”)
- External / audible play: **out of scope** for this map

**Skills every session should consult:** `domain-modeling`, `grilling` (HITL tickets), `research` / `prototype` as labelled; `CONTEXT.md`; `docs/research-twitter-video-in-tui.md`; prototype at `cmd/xeeting-timeline-videospike` + `internal/prototype/timelinevideo/` on branch `research/twitter-video-in-tui`.

**Wayfinder rule:** resolve **one** ticket per session (except research). Plan decisions — do not implement the Reader feature from this map unless Notes are amended.

## Decisions so far

- [Live GraphQL Video payload and CDN fetch](issues/01-live-graphql-video-cdn.md) — Current GraphQL features return full `video_info.variants`; cookie-less GETs to poster/MP4 CDNs work like photos
- [Kitty in-thumb preview mechanism on Ghostty](issues/02-kitty-inthumb-mechanism.md) — Assume repeated `a=t` PNG retransmit to same U=1 image id; Ghostty does not implement Kitty animation (`a=f`/`a=a`)
- [Inline Timeline preview prototype verdict](issues/03-inline-preview-prototype-verdict.md) — Silent in-thumb Kitty preview locked; chrome must match Reader Timeline; implement fetch-from-X next

## Not yet specified

- Exact frame pipeline costs (CPU/memory) once live MP4s are in play — may need a follow-on spike after live-payload research
- Whether mixed photo+Video Detail carousel UX needs extra chrome beyond `n`/`p` (graduate after Detail-adjacent tickets)
- Implementation plan / issue breakdown (after destination design package exists)

## Out of scope

- Fullscreen or TTY-takeover playback (`mpv` via `ExecProcess`, external window as the primary path)
- Mouse-hover activation
- Audible Timeline/Detail autoplay
- Key to open external player / browser for sound (later effort)
- Compose / upload Video
- Changing home Timeline source or Session auth
