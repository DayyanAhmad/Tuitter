# Research: Pretty X/Twitter CLI (xeet-like) + Ghostty / “ghosttylib”

**Date:** 2026-07-23  
**Scope:** Primary sources only (GitHub source, Ghostty docs/site, crates.io, installed Ghostty 1.3.1 headers/pkg-config).  
**Workspace:** `/home/tk-lpt-1339/Data/goofy things/xeeting`

---

## Executive verdict

1. **[melqtx/xeet](https://github.com/melqtx/xeet) is Go, not Rust.** It is a **tweet composer** (Bubble Tea + Lip Gloss), not a home-timeline browser with inline full-color media. It does **not** render images in the terminal.
2. **There is no crate or product named `ghosttylib`.** The real name is **`libghostty`** / **`libghostty-vt`**. crates.io returns *crate `ghosttylib` does not exist*.
3. **`libghostty-vt` is for embedding/parsing terminal emulation** (build a terminal, parse VT, inspect Kitty graphics *as a terminal*). It is **not** the library you use to paint a pretty TUI *inside* Ghostty.
4. To get the screenshot look (selection highlight + inline images) on Ghostty 1.3.1: **run a normal TUI (e.g. Rust `ratatui` + `ratatui-image`) inside Ghostty**, which already implements the **Kitty graphics protocol** as a **host**. Linking libghostty is optional and usually the wrong tool for this goal.

---

## 1. xeet repo analysis ([melqtx/xeet](https://github.com/melqtx/xeet))

### Sources fetched

| Artifact | URL / path |
| --- | --- |
| Repo metadata | `https://api.github.com/repos/melqtx/xeet` |
| Language breakdown | `https://api.github.com/repos/melqtx/xeet/languages` → **Go only** (`Go`: 22015 bytes) |
| Tree (main) | `https://api.github.com/repos/melqtx/xeet/git/trees/main?recursive=1` |
| Clone | `/tmp/xeet-research` (shallow clone of `main`) |
| README | `https://raw.githubusercontent.com/melqtx/xeet/main/README.md` |
| Module deps | `/tmp/xeet-research/go.mod` |
| UI | `/tmp/xeet-research/cmd/root.go` |
| API | `/tmp/xeet-research/pkg/api/simple.go` |
| Auth | `/tmp/xeet-research/cmd/auth.go` |
| Config/crypto | `/tmp/xeet-research/pkg/config/config.go` |

There is **no `Cargo.toml`** on `main` (HTTP 404 for `https://raw.githubusercontent.com/melqtx/xeet/main/Cargo.toml`). Branches: `main`, `release/v1.0.0` — same Go layout on both.

### Stack (corrected)

| Layer | Choice | Evidence |
| --- | --- | --- |
| Language | **Go 1.24.6** | `go.mod`: `module xeet` / `go 1.24.6` |
| CLI | Cobra | `github.com/spf13/cobra` |
| TUI | **Charm Bubble Tea** | `github.com/charmbracelet/bubbletea` |
| Styling | **Lip Gloss** | `github.com/charmbracelet/lipgloss` |
| Auth HTTP | OAuth 1.0a | `github.com/dghubble/oauth1` |
| Config | Viper + `~/.xeet.yaml` | `pkg/config/config.go` |
| Clipboard (paste image/text) | `golang.design/x/clipboard` | `cmd/root.go` |

**Not used:** Rust, ratatui, viuer, Kitty/iTerm graphics libraries, sixel.

README title is literally **“Xeet (older version)”** and describes a **posting** UI, not a timeline ([README](https://raw.githubusercontent.com/melqtx/xeet/main/README.md)).

### How it “renders” images

It **does not** draw images in the terminal.

- Paste path reads clipboard image bytes (`clipboard.Read(clipboard.FmtImage)`) and sets `hasImage` / `imageData` (`cmd/root.go`).
- View only appends a **text placeholder**: `"[image1.jpg]"` when `hasImage` is true (`cmd/root.go` View()).
- Upload path POSTs multipart media to `https://upload.twitter.com/1.1/media/upload.json`, then posts JSON to `https://api.x.com/2/tweets` with `media.media_ids` (`pkg/api/simple.go`).

**Image protocol:** none (no Kitty APC/`\x1b_G`, no iTerm OSC 1337, no sixel).

### Architecture highlights for the “pretty” UI that *does* exist

What the public repo actually styles:

- Large ASCII **“XEET”** banner in blue `#3b82f6` via Lip Gloss (`cmd/root.go`).
- Rounded bordered input box (Lip Gloss `RoundedBorder`, same blue).
- Simple states: editing / posting / posted / error.
- Character counter `n/280`.

What the user’s screenshot description implies (ASCII **cat**, **home timeline**, `>` selection, **inline full-color images**, like/reply counts, position indicator) is **not present** in this repository’s source tree. No timeline fetch, no list widget, no graphics protocol.

**Hypothesis (skeptical):** the screenshot is another app, a private/newer build, or a design mock conflated with this repo. Related but different public “Xeet” namesakes are also **post-only** CLIs, e.g. Rust [adrianjmejias/Xeet](https://github.com/adrianjmejias/Xeet) (`twitter-v2` + `clap` + `colored` — no ratatui, no image protocol; `Cargo.toml` / README).

### Auth / Twitter (X) API approach

From `cmd/auth.go` + `pkg/api/simple.go` + README:

- Developer portal credentials at [developer.x.com](https://developer.x.com/).
- Two flows in `xeet auth`:
  1. **Easy:** PIN-based OAuth 1.0a (browser) after entering consumer key/secret.
  2. **Manual:** all four of API Key, API Secret, Access Token, Access Token Secret.
- Runtime: OAuth 1.0a signing via `dghubble/oauth1`.
- Endpoints used:
  - `POST https://api.x.com/2/tweets`
  - `POST https://upload.twitter.com/1.1/media/upload.json`
  - `GET https://api.x.com/2/users/me` (credential verify)
- Secrets: AES-GCM encryption into `~/.xeet.yaml`; key file `~/.xeet.key` (`pkg/config/config.go`). README claims mode `600` for config files.
- Rate limit: client-side limiter ~1 request / 15s (`pkg/api/simple.go`).
- TODO explicitly complains about X API pricing and wants alternatives (`TODO.md`).

There is **no home timeline / lookup timeline** client code in the public tree.

### Key dependencies (`go.mod` direct)

```
github.com/charmbracelet/bubbletea v1.3.6
github.com/charmbracelet/lipgloss v1.1.0
github.com/dghubble/oauth1 v0.7.3
github.com/manifoldco/promptui v0.9.0
github.com/spf13/cobra v1.9.1
github.com/spf13/viper v1.20.1
golang.design/x/clipboard v0.7.1
golang.org/x/time v0.12.0
```

### Implication for “fork xeet”

Forking **melqtx/xeet** gives you a polished **composer**, not the timeline+images screenshot. Matching that look is **greenfield UI work** (or finding a different reference app), regardless of language.

---

## 2. What is “ghosttylib”?

### Name check (skeptical)

| Name | Exists? | Source |
| --- | --- | --- |
| **`ghosttylib`** | **No** as crates.io crate | `GET https://crates.io/api/v1/crates/ghosttylib` → `crate \`ghosttylib\` does not exist` |
| **`libghostty`** | Yes (project / family name) | [Ghostty README](https://raw.githubusercontent.com/ghostty-org/ghostty/main/README.md), [About](https://ghostty.org/docs/about), [mitchellh blog 2025-09-22](https://mitchellh.com/writing/libghostty-is-coming) |
| **`libghostty-vt`** | Yes (first shippable library) | Same blog; pkg-config on this machine; [Doxygen tip docs](https://libghostty.tip.ghostty.org/index.html) |
| crates.io `libghostty` | Placeholder, **yanked** | `https://crates.io/api/v1/crates/libghostty` (yanked `0.1.0`, description “libghostty bindings”) |
| crates.io `libghostty-vt` / `libghostty-vt-sys` | Real Rust bindings | `https://crates.io/api/v1/crates/libghostty-vt` (repo [Uzaaft/libghostty-rs](https://github.com/Uzaaft/libghostty-rs)) |
| crates.io `ratatui-ghostty` | Real, but embeds VT *into* ratatui | [codeberg.org/jint/ratatui-ghostty](https://codeberg.org/jint/ratatui-ghostty) |

**User almost certainly means `libghostty` / `libghostty-vt`, not a separate “ghosttylib” package.**

### Clarifying the three interpretations

#### (a) libghostty — embed Ghostty terminal / VT engine

**Yes, this is the official direction.**

- Ghostty README: *“A native GUI or embeddable library via `libghostty`.”* Roadmap step 5 “Cross-platform `libghostty` for Embeddable Terminals” marked ✅ on `main` ([README](https://raw.githubusercontent.com/ghostty-org/ghostty/main/README.md)).
- First component: **`libghostty-vt`** — parse sequences, maintain terminal state; zero-dependency VT core ([blog](https://mitchellh.com/writing/libghostty-is-coming)).
- Full GUI embedding: internal C API in `include/ghostty.h` (*“only consumer … is the macOS app”* / not general-purpose yet) — [ghostty.h](https://raw.githubusercontent.com/ghostty-org/ghostty/main/include/ghostty.h).
- Demo terminal: [ghostty-org/ghostling](https://github.com/ghostty-org/ghostling) (Raylib + libghostty-vt).
- Ecosystem list: [Uzaaft/awesome-libghostty](https://github.com/Uzaaft/awesome-libghostty) (terminals, editors, WASM, Rust/Go/Swift bindings — **not** Twitter TUIs).

**Ghostty 1.3 release notes** ([1.3.0 notes](https://ghostty.org/docs/install/release-notes/1-3-0), source MDX on ghostty-org/website): libghostty was extracted during the 1.3 cycle; Zig module + WIP C API; **no tagged libghostty release yet**; separate versioning from the GUI. WIP C docs: https://libghostty.tip.ghostty.org/

**Historical contrast:** 1.2 notes said Windows and “libghostty as a standalone library” were **not** planned for the 1.3 *GUI* cycle as a focus ([1.2.0 release notes](https://ghostty.org/docs/install/release-notes/1-2-0)). 1.3 then still shipped libghostty work as a parallel extraction, not a stable public product release.

#### (b) Ghostty’s Kitty graphics / image protocol support as a **host**

**Also yes — and this is what makes pretty inline images in a TUI possible.**

- Ghostty README claims support for “Kitty graphics protocol, Kitty image protocol, …” among modern sequences ([README](https://raw.githubusercontent.com/ghostty-org/ghostty/main/README.md)).
- Config key `image-storage-limit` documents “image data (e.g. the Kitty image protocol) per terminal screen”; default 320MB; `0` disables ([`src/config/Config.zig` on Ghostty](https://raw.githubusercontent.com/ghostty-org/ghostty/v1.3.1/src/config/Config.zig) — field `@\"image-storage-limit\"`).
- For **apps that run inside Ghostty**, the relevant public docs are **Terminal API (VT) control sequences**, not libghostty: https://ghostty.org/docs/vt/ — “APIs for developers writing applications that run in Ghostty.”

#### (c) A Rust crate wrapping Ghostty

Several exist; none are named ghosttylib:

| Crate | Role |
| --- | --- |
| `libghostty-vt` / `libghostty-vt-sys` | FFI to libghostty-vt |
| `ratatui-ghostty` | Render a **libghostty Terminal** *inside* a ratatui buffer (embed a terminal widget / multiplexer) — **opposite** of “Twitter timeline that draws images” |
| Yanked `libghostty` | Unusable placeholder |

### What APIs exist for rich TUI / images?

Split by **who you are**:

| Role | API | Use for xeet-like TUI? |
| --- | --- | --- |
| **App inside Ghostty** | Emit VT/OSC/Kitty graphics sequences to stdout; Ghostty interprets them | **Yes** — this is the path |
| **libghostty-vt consumer** | C/Zig: parse VT, maintain grid; tip/main also has Kitty graphics **storage inspection** for *terminals* ([`include/ghostty/vt/kitty_graphics.h`](https://raw.githubusercontent.com/ghostty-org/ghostty/main/include/ghostty/vt/kitty_graphics.h), example `example/c-vt-kitty-graphics/`) | **No** for painting a timeline — you’d be writing a terminal emulator |
| **libghostty full embed** (`ghostty.h` surfaces) | Embed a Ghostty surface in another GUI | Wrong product shape for a CLI TUI |

### This machine: Ghostty 1.3.1 + packaged `libghostty-vt`

Verified locally:

```
ghostty +version  →  Ghostty 1.3.1 (stable, GTK)
pkg-config libghostty-vt → Version: 0.1.0
Headers: /usr/include/ghostty/vt.h
         /usr/include/ghostty/vt/{allocator,color,key,osc,paste,result,sgr,wasm}.h
Library: /usr/lib/libghostty-vt.so.0.1.0
```

**Local 0.1.0 headers are a narrow slice** (OSC/SGR/key/paste/wasm). They do **not** include tip/main’s `terminal.h`, `render.h`, or `kitty_graphics.h`. So even if you link the distro `libghostty-vt`, you do **not** get the tip Doxygen “full terminal + Kitty placement iterator” surface from this package.

`vt.h` on disk warns: *“incomplete, work-in-progress API… definitely going to change.”*

### Can you BUILD a TUI *with* libghostty, or is Ghostty just the host?

**Ghostty-the-app is the host** for a normal TUI.

- You **can** build TUIs that *embed* libghostty-vt (e.g. `ratatui-ghostty` multiplexer demos) — those apps **are** terminal emulators/widgets.
- You **should not** need libghostty to build a Twitter timeline TUI with inline images. Emit Kitty graphics (via `ratatui-image` / `viuer` / raw protocol) while running **under** Ghostty.

**One-line rule:**  
`libghostty*` = be the terminal.  
Kitty graphics sequences = talk *to* the terminal (Ghostty).

---

## 3. Feasibility: recreating the pretty look

### Recommended approach (Rust TUI + inline images on Ghostty)

| Layer | Recommendation | Why |
| --- | --- | --- |
| Host terminal | **Ghostty 1.3.1** (already installed) | Kitty image protocol + `image-storage-limit` |
| TUI framework | **`ratatui`** | Mature immediate-mode TUI; selection/`>` highlighting is ordinary widgets |
| Images | **`ratatui-image`** | Explicit backends: Sixel, Kitty, iTerm2, halfblocks; README showcases include **Ghostty** ([ratatui/ratatui-image](https://github.com/ratatui/ratatui-image), crates.io `ratatui-image`) |
| Alt image helper | `viuer` | Simpler print-to-terminal images; weaker integration with complex ratatui layouts |
| Avoid for this goal | `iced` | GUI toolkit, not a terminal TUI |
| Avoid for this goal | Linking `libghostty-vt` / `ratatui-ghostty` | Wrong abstraction (embed VT engine) |

Go alternative matching xeet’s stack: Bubble Tea + a Go Kitty graphics helper — possible, but Rust/`ratatui-image` has clearer Ghostty-tested image widget support today.

### Does Ghostty support Kitty graphics well enough?

**Yes for this use case**, based on primary claims:

- Feature advertised on Ghostty README (Kitty graphics / image protocol).
- Dedicated per-screen `image-storage-limit` (default 320MB) in 1.3.1 `Config.zig`.
- `ratatui-image` maintains a screenshot suite that includes Ghostty ([README](https://github.com/ratatui/ratatui-image)).

Caveats (engineering, not blockers):

- Immediate-mode TUIs must **reserve cells** so redraws don’t wipe Kitty placements (`ratatui-image` exists specifically for this).
- Multiplexers (tmux/zellij) often break or degrade Kitty graphics — prefer bare Ghostty panes.
- Ensure `image-storage-limit` ≠ 0.

### Fork xeet vs greenfield

| Path | Pros | Cons |
| --- | --- | --- |
| **Fork melqtx/xeet** | Auth/crypto/post/media upload already done; Lip Gloss aesthetic starter | No timeline; no inline images; Go not Rust; README marks “older version”; still greenfield for screenshot UI |
| **Fork Rust “Xeet” clones** | Rust | Still post-only CLIs; less polished than melqtx |
| **Greenfield Rust TUI** | Can target timeline+images+selection from day one; best Ghostty image story via `ratatui-image` | Must reimplement auth/API; X API cost/access is the hard part (xeet `TODO.md` agrees) |

**Feasibility of the look:** high on Ghostty.  
**Feasibility of full X timeline product:** dominated by **API access/pricing**, not by terminal graphics.

---

## 4. Concrete recommendation for `xeeting`

### Best path to “looks like the screenshot”

1. Treat **Ghostty as host** (already true).
2. **Greenfield** (or radical rewrite): Rust **`ratatui` + `ratatui-image` (Kitty)** + async HTTP client for X.
3. Steal **UX ideas** from xeet (blue brand color `#3b82f6`, ASCII logo treatment, tight chrome) but **do not expect** to reuse timeline/image rendering code — it isn’t there.
4. Optionally reuse xeet’s **auth/storage ideas** (OAuth 1.0a, encrypted secrets) as a design reference, reimplemented in Rust — or call out that paid X API tiers may force alternate backends (xeet’s own TODO).

### What “ghosttylib” / libghostty actually helps with vs doesn’t

| Helps | Doesn’t help |
| --- | --- |
| Building another terminal emulator, SSH client, editor terminal pane, WASM terminal | Drawing tweet images in a CLI running *inside* Ghostty |
| Parsing/inspecting VT / Kitty graphics **as the emulator** (tip APIs) | Replacing `ratatui` / Bubble Tea for app UI |
| Experimenting with `libghostty-vt` 0.1.0 parsers (OSC/SGR) on this machine | Providing a stable, versioned “ghosttylib” product (none tagged yet per 1.3 notes) |

### Suggested tech stack

```
Host:     Ghostty 1.3.1 (Kitty graphics protocol enabled; image-storage-limit default OK)
Language: Rust (user preference) — or Go if maximizing reuse of xeet patterns
TUI:      ratatui
Images:   ratatui-image (Kitty protocol primary; halfblocks fallback)
HTTP:     reqwest + OAuth1 (or official X SDK if acceptable)
Config:   encrypted secrets analogous to ~/.xeet.yaml
Do not:   depend on crate "ghosttylib" (doesn’t exist)
Do not:   link libghostty-vt unless embedding a terminal widget
```

### Tradeoffs summary

- **Pretty inline images** → protocol to Ghostty host (`ratatui-image`), not libghostty.
- **libghostty curiosity** → fine as a side experiment / learning path; orthogonal to the screenshot goal.
- **xeet fork** → good for composer/auth lessons; bad as the bulk of a timeline+media TUI.
- **X API** → largest non-terminal risk (cost, endpoints for home timeline, media CDN fetch for display).

---

## Appendix A — Primary source index

| Topic | Source |
| --- | --- |
| xeet README | https://raw.githubusercontent.com/melqtx/xeet/main/README.md |
| xeet go.mod / sources | https://github.com/melqtx/xeet (clone `/tmp/xeet-research`) |
| Ghostty docs home / VT API | https://ghostty.org/docs/ · https://ghostty.org/docs/vt/ |
| Ghostty 1.2 / 1.3 release notes | https://ghostty.org/docs/install/release-notes/1-2-0 · …/1-3-0 |
| libghostty announcement | https://mitchellh.com/writing/libghostty-is-coming |
| libghostty C tip docs | https://libghostty.tip.ghostty.org/ |
| Ghostty README + headers | https://github.com/ghostty-org/ghostty |
| Ghostling | https://github.com/ghostty-org/ghostling |
| awesome-libghostty | https://github.com/Uzaaft/awesome-libghostty |
| Kitty graphics protocol (external spec) | https://sw.kovidgoyal.net/kitty/graphics-protocol/ |
| ratatui-image | https://github.com/ratatui/ratatui-image · https://crates.io/crates/ratatui-image |
| ratatui-ghostty | https://codeberg.org/jint/ratatui-ghostty · https://crates.io/crates/ratatui-ghostty |
| libghostty-rs | https://github.com/Uzaaft/libghostty-rs · https://crates.io/crates/libghostty-vt |
| Local Ghostty | `ghostty +version` → 1.3.1; `pkg-config libghostty-vt` → 0.1.0 |

## Appendix B — Screenshot vs public xeet (gap table)

| Screenshot claim | In melqtx/xeet `main`? |
| --- | --- |
| ASCII cat logo | No (block “XEET” letters only) |
| Blue “xeet” brand | Partial (blue ASCII + borders) |
| Home timeline | No |
| Selected post `>` + blue highlight | No |
| Inline full-color images | No (text `[image1.jpg]` only) |
| Like/reply counts | No |
| Position indicator | No |
| Written in Rust | **No — Go** |

---

*End of research note.*
