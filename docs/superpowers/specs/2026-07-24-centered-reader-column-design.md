# Centered Reader column (80-col cap)

**Date:** 2026-07-24  
**Status:** approved (grilling) — ready for tickets/implementation  
**Product:** tuitter  
**Glossary:** [`CONTEXT.md`](../../../CONTEXT.md)  
**PRD:** [`.scratch/centered-reader-column/spec.md`](../../../.scratch/centered-reader-column/spec.md)

## Goal

Give the Reader equal side margins on wide terminals by rendering chrome + page + footer in one **centered column capped at 80 cols**, left-aligned inside the column.

## Locked rules

| Topic | Decision |
| --- | --- |
| Alignment | Centered column; content left-aligned inside |
| Cap | **80** cols |
| Narrow (≤80) | Full width; no side margins |
| Wide (>80) | Equal left/right margins; odd leftover 1 col on one side OK |
| Scope | Brand, errors, Timeline, Detail, help, footer — all in column |
| Chrome vs Posts | Chrome flush to column edge; Posts keep ~2-col inner indent / Focus caret |
| Replies | Relative indent inside the column (unchanged relationship) |
| Kitty Media | Placeholder indent includes column left margin |
| Resize | Recenter on every `WindowSizeMsg` |
| Ship | Timeline + Detail together |

## Success look

~120-col pane → ~10-col margin each side + 80-col Reader strip.

## Non-goals

Configurable width, side-by-side Media return, avatars, video, Session/Like/API changes.
