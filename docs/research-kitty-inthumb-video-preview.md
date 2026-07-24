# Research: Kitty in-thumb silent Video preview under Ghostty

**Date:** 2026-07-24  
**Ticket:** [`.scratch/timeline-inline-video/issues/02-kitty-inthumb-mechanism.md`](../.scratch/timeline-inline-video/issues/02-kitty-inthumb-mechanism.md)  
**Question:** For silent Video preview inside an existing Kitty **U=1** Timeline thumb under **Ghostty**, what mechanism should the design assume — repeated `a=t` PNG retransmit to the same image id (current prototype), Kitty graphics animation (`a=f` / `a=a`), or something else — and what do first-party Kitty/Ghostty sources say about coexistence with Bubble Tea redraw and multiple U=1 images?  
**Primary sources only:** Kitty graphics protocol (Kovid Goyal), Ghostty README + Ghostty `src/terminal/kitty/*` (tag/channel matching installed Ghostty **1.3.1** and current `main`), this repo’s `internal/kittyimg`, ADR 0011, timeline video prototype.  
**Related:** [`research-twitter-video-in-tui.md`](research-twitter-video-in-tui.md), [`spike-timeline-video-prototype.md`](spike-timeline-video-prototype.md), [`spike-go-termimg-unicode.md`](spike-go-termimg-unicode.md)

---

## 1. Executive verdict

| Option | Verdict under Ghostty + xeeting U=1 stack |
| --- | --- |
| **Repeated `a=t` retransmit of PNG frames to the same image id** | **Assume this for design** — Ghostty replaces image bytes for an existing id (generation bump); U=1 placeholders keep binding to that id; matches `internal/kittyimg` / prototype |
| **Kitty animation (`a=f` / `a=a` / `a=c`)** | **Do not assume** — first-party Kitty documents it; **Ghostty returns `ERROR: unimplemented action`** for those actions |
| **Something else** (mpv VO, `a=T` cursor place, ClearAll+reseed every frame) | **Out of product path** for Focus-inline silent preview; fights ADR 0011 / Bubble Tea |

**Bottom line:** Design silent in-thumb preview as **client-driven full-frame PNG retransmission** (`a=t`, `f=100`, `q=2`, same `i=<id>`) into an already-seeded U=1 thumb. Keep placeholders in `View()`; do not rely on Kitty animation while Ghostty is the host.

---

## 2. What first-party Kitty says

### 2.1 Unicode placeholders (U=1) + host redraw

Source: [Kitty graphics protocol — Unicode placeholders](https://sw.kovidgoyal.net/kitty/graphics-protocol/#unicode-placeholders) (added in Kitty 0.28.0).

| Claim | Protocol text (paraphrase + key terms) |
| --- | --- |
| Host apps that redraw text can host images | Placeholders are normal Unicode (`U+10EEEE` + diacritics); “Unicode aware application will move it around as needed when they redraw their screens” — examples include tmux, vim, weechat |
| Quiet transmit | Create image with graphics APCs in **quiet mode `q=2`** “so that there are no responses from the terminal that could confuse the host application” |
| Virtual placement | After transmit (no cursor display), `a=p,U=1,i=…,c=…,r=…` creates a **virtual** placement; cells with matching FG-encoded image id show the image |
| Real U=1 pixels ≠ protocol placements | “Real images displayed on top of Unicode placeholders are not considered placements… they should be moved, deleted, or modified by manipulating the underlying Unicode placeholder as normal text” |

**Implication for Bubble Tea:** Kitty’s own rationale for U=1 is coexistence with a host that owns the cell grid and redraws it. That is the ADR 0011 / Charm path: seed APC once (or on media ready); `View()` emits placeholders only.

### 2.2 Animation (`a=f` / `a=a`)

Source: [Kitty graphics protocol — Animation](https://sw.kovidgoyal.net/kitty/graphics-protocol/#animation) (animation support from Kitty 0.20.0; composition from 0.22.0).

| Mechanism | Role |
| --- | --- |
| `a=f` | Transmit animation **frame** data for an existing image id (`i` / `I`) |
| `a=a` | **Control** animation: set current frame (`c=`), start/stop (`s=`), gaps (`z=`), loops (`v=`) |
| `a=c` | Compose rectangles between frames |

Design goals stated by Kitty: support **client-driven** and **terminal-driven** animation; allow **delta** frames for efficiency. Terminal-driven mode needs gaps + `s=2`/`s=3` so the terminal advances frames without the client spinning.

**Implication:** On a full Kitty host, animation is the “proper” protocol for looping silent preview. It is **not** what Ghostty implements today (see §3).

### 2.3 Retransmit of the same image id (`a=t`)

Source: [Kitty graphics protocol — Tracking and managing images](https://sw.kovidgoyal.net/kitty/graphics-protocol/) (section note under image/placement ids).

Kitty states that when **re-transmitting** image data for a specific id, **the existing image and all its placements must be deleted**; new data replaces old but is **not displayed until a placement is created** (avoids divergent behavior when unrelated programs reuse ids).

**Tension with U=1 preview:** The timeline prototype retransmits `a=t` to the same id **without** re-emitting `a=p,U=1`, relying on placeholders already on screen. Strict Kitty wording is about deleting placements and requiring a new place for cursor placements. U=1 “real” pixels are explicitly **not** placements; virtual placements are a separate prototype. Ghostty’s actual replace behavior is what the product host does (§3.2). Design should treat **Ghostty’s replace-in-place + generation bump** as the operative contract for this Reader, and note Kitty’s stricter placement-delete wording as a portability caveat if the host were ever pure Kitty.

### 2.4 Multiple images

Kitty: image ids are a **global namespace**; collisions are easy; FG color encodes id (optional third diacritic for high byte). Multiple images on screen = multiple distinct ids + matching placeholder runs. Quiet mode still applies per transmit.

---

## 3. What first-party Ghostty says / does

### 3.1 Documented support (high level)

Ghostty README (`main`): Ghostty supports “the Kitty graphics protocol, Kitty image protocol, …” among modern sequences.  
Source: https://raw.githubusercontent.com/ghostty-org/ghostty/main/README.md

Ghostty VT docs index points at Kitty’s protocol for graphics semantics; Ghostty’s own site does **not** publish a separate animation completeness matrix.  
Source: https://ghostty.org/docs/vt

Installed host for this research: **Ghostty 1.3.1** (`ghostty --version`).

### 3.2 Animation: unimplemented in Ghostty

Ghostty Kitty graphics module header still lists **animation** under unimplemented TODOs:

```text
//! Unimplemented features that are still todo:
//! - shared memory transmit
//! - virtual placement w/ unicode
//! - animation
```

Source: https://raw.githubusercontent.com/ghostty-org/ghostty/refs/tags/v1.3.1/src/terminal/kitty/graphics.zig  
(Same list on `main` as of this research.)

**Executable behavior** (not just the comment): `graphics_exec.zig` maps `a=f` / `a=a` / `a=c` to an error response:

```text
.transmit_animation_frame,
.control_animation,
.compose_animation,
=> .{ .message = "ERROR: unimplemented action" },
```

Source: https://raw.githubusercontent.com/ghostty-org/ghostty/refs/tags/v1.3.1/src/terminal/kitty/graphics_exec.zig  
(Parser accepts the actions in `graphics_command.zig`; execute rejects them.)

**Note on the stale “virtual placement w/ unicode” TODO:** Unicode placeholders **are** implemented in `graphics_unicode.zig` (placeholder `U+10EEEE`, virtual placement iteration). ADR 0011 and the Reader already depend on that path under Ghostty. Treat the module header’s unicode bullet as **stale**; treat the **animation** bullet + `ERROR: unimplemented action` as **authoritative**.

### 3.3 Retransmit same id: supported (generation bump)

Ghostty `ImageStorage.addImage`: “free any existing image with the same ID” then store new bytes; stamps a fresh **generation** so renderer texture caches detect content change even when dimensions are identical.

Unit test: `kittygfx retransmit same id gets fresh image generation` transmits `a=t,…,i=1` twice and asserts `gen2 > gen1`.

Sources:

- https://raw.githubusercontent.com/ghostty-org/ghostty/main/src/terminal/kitty/graphics_storage.zig (`addImage`)
- https://raw.githubusercontent.com/ghostty-org/ghostty/main/src/terminal/kitty/graphics_exec.zig (retransmit test)

This is the mechanism the timeline video prototype uses: placeholders stay; pixels update.

### 3.4 Quiet mode

Ghostty honors `q` on transmit (including chunk inheritance). `q=2` suppresses responses — required so Bubble Tea’s stdin is not polluted with Kitty OK/ERROR APCs. Matches Kitty’s U=1 guidance and `internal/kittyimg` (`q=2` on transmit and placement).

---

## 4. Relation to `internal/kittyimg` and ADR 0011

### 4.1 ADR 0011

[`docs/adr/0011-kitty-unicode-placeholders.md`](adr/0011-kitty-unicode-placeholders.md): crisp Media uses Kitty **unicode placeholders under Bubble Tea**; reject raw Kitty APC transmit-and-display mid-`View` (ghosted in Ghostty); Ghostty is the target host.

In-thumb Video preview must stay on that seam: **placeholders in the Charm grid**, APC seed/update **outside** of painting the full View string as cursor-placed `a=T`.

### 4.2 `internal/kittyimg`

[`internal/kittyimg/payload.go`](../internal/kittyimg/payload.go):

- `Build`: `a=t` (default action) PNG transmit (`f=100`, `t=d`, `i=…`, `q=2`) + `a=p,U=1,i=…,c=…,r=…,q=2` + flow placeholders (`U+10EEEE` + diacritics + FG id)
- No `a=f` / `a=a`
- `ClearAll`: `a=d` — Reader must **not** use this when updating one thumb among many

### 4.3 Prototype (evidence that `a=t` retransmit fits Bubble Tea)

[`internal/prototype/timelinevideo/frames.go`](../internal/prototype/timelinevideo/frames.go) `TransmitPNG`: same APC shape as `kittyimg` transmit, **no** re-place.  
[`cmd/xeeting-timeline-videospike`](../cmd/xeeting-timeline-videospike/main.go): seed posters via `kittyimg.Build`; on tick, `TransmitPNG` to the Post’s image id; Bubble Tea keeps running.

Spike note: [`docs/spike-timeline-video-prototype.md`](spike-timeline-video-prototype.md).

### 4.4 Multiple U=1 thumbs in the Reader

[`internal/ui/media_render.go`](../internal/ui/media_render.go): allocates distinct `nextImageID` per active media; `defaultSeedKitty` comment — **“Do not ClearAll here — Timeline may show several images at once.”** Preview design must update **one** id’s bytes and leave other ids alone.

---

## 5. Coexistence summary (Bubble Tea + multiple U=1)

| Concern | First-party / in-repo guidance |
| --- | --- |
| Host redraw | Kitty U=1: placeholders are text; host may redraw freely |
| APC responses vs TUI input | Kitty: use `q=2`; Ghostty respects quiet; xeeting already does |
| Mid-View `a=T` cursor place | Rejected by ADR 0011 (ghosting under Ghostty) |
| Multiple thumbs | Distinct image ids; never ClearAll on single-thumb frame update |
| Frame updates | Ghostty: `a=t` replace same id + generation; keep U=1 placeholders in `View()` |
| Kitty animation | Documented by Kitty; **unimplemented on Ghostty** → cannot be the design assumption for this product host |

---

## 6. Design recommendation

**Assume: repeated `a=t` retransmit of PNG (or decoded raster) frames to the same Kitty image id**, on top of the existing ADR 0011 / `kittyimg` U=1 pipeline.

Do **not** assume Ghostty will run terminal-driven or client-driven Kitty animation (`a=f` / `a=a`) until Ghostty implements those actions (today: explicit error).

Optional future (out of this ticket): if Ghostty ships animation, a superseding ADR could switch the Focus-preview path to `a=f`+`a=a` for bandwidth/CPU — not the baseline design now.

---

## 7. Sources

| Source | URL / path |
| --- | --- |
| Kitty graphics protocol (full, incl. animation + unicode placeholders) | https://sw.kovidgoyal.net/kitty/graphics-protocol/ |
| Kitty animation section | https://sw.kovidgoyal.net/kitty/graphics-protocol/#animation |
| Kitty unicode placeholders section | https://sw.kovidgoyal.net/kitty/graphics-protocol/#unicode-placeholders |
| Ghostty README (Kitty graphics claim) | https://raw.githubusercontent.com/ghostty-org/ghostty/main/README.md |
| Ghostty VT docs | https://ghostty.org/docs/vt |
| Ghostty `graphics.zig` (unimplemented list) | https://raw.githubusercontent.com/ghostty-org/ghostty/refs/tags/v1.3.1/src/terminal/kitty/graphics.zig |
| Ghostty `graphics_exec.zig` (animation → ERROR; retransmit tests) | https://raw.githubusercontent.com/ghostty-org/ghostty/refs/tags/v1.3.1/src/terminal/kitty/graphics_exec.zig |
| Ghostty `graphics_storage.zig` (`addImage` replace + generation) | https://raw.githubusercontent.com/ghostty-org/ghostty/main/src/terminal/kitty/graphics_storage.zig |
| Ghostty `graphics_unicode.zig` (U=1 implementation) | https://raw.githubusercontent.com/ghostty-org/ghostty/main/src/terminal/kitty/graphics_unicode.zig |
| ADR 0011 | [`docs/adr/0011-kitty-unicode-placeholders.md`](adr/0011-kitty-unicode-placeholders.md) |
| `internal/kittyimg` | [`internal/kittyimg/payload.go`](../internal/kittyimg/payload.go) |
| Timeline video prototype | [`internal/prototype/timelinevideo/frames.go`](../internal/prototype/timelinevideo/frames.go), [`cmd/xeeting-timeline-videospike`](../cmd/xeeting-timeline-videospike) |
