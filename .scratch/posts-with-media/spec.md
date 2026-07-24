# Posts with Media — Timeline side-by-side

Status: ready-for-agent

Glossary: `CONTEXT.md`  
Design: `docs/superpowers/specs/2026-07-24-posts-with-media-design.md`  
ADRs: `docs/adr/0006`, `0007`, `0011`, `0012`

## Problem Statement

Timeline Media Posts still stack image under text. That reads less like an X card and wastes horizontal space in Ghostty.

## Solution

On a wide Timeline, Media Posts use a side-by-side card (thumb left, body right, no avatars), with locked overflow, sizing, loading, `+N`, and narrow fallback rules from the design doc. Detail stays stacked; replies are deferred.

## Test seam

Reader UI model rendered `View` / post layout and height budgeting (same family as existing `layout_media`, `wrap`, `media_indent`, `viewport` tests).
