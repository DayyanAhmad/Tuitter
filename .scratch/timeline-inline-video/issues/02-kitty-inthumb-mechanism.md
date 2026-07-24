# 02 — Kitty in-thumb preview mechanism on Ghostty

**Type:** research  
**Status:** resolved  
**Blocked by:** None — can start immediately.

## Question

For silent Video preview inside an existing Kitty **U=1** Timeline thumb under **Ghostty**, what mechanism should the design assume: repeated `a=t` retransmit of PNG frames to the same image id (current prototype), Kitty graphics **animation** (`a=f` / `a=a`), or something else — and what does first-party Kitty/Ghostty documentation say about coexistence with Bubble Tea redraw and multiple U=1 images on screen?

Cite primary sources only; relate findings to `internal/kittyimg` and ADR 0011.

## Answer

**Assume repeated `a=t` PNG retransmit to the same image id** (current prototype / `kittyimg` shape). Do **not** assume Kitty animation (`a=f` / `a=a`): Ghostty returns `ERROR: unimplemented action` for those. U=1 + `q=2` is Kitty’s intended coexistence with host redraw (Bubble Tea); keep distinct ids for multiple thumbs and avoid `ClearAll` on frame updates.

Research: [`docs/research-kitty-inthumb-video-preview.md`](../../../docs/research-kitty-inthumb-video-preview.md)

## Comments
