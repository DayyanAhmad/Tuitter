# Timeline stacked Media — text above, image below

Status: ready-for-agent

Glossary: `CONTEXT.md`  
Design: `docs/superpowers/specs/2026-07-24-timeline-stacked-media-design.md`  
ADRs: `docs/adr/0006`, `0007`, `0011`, `0012`

## Problem Statement

Wide Timeline Media Posts put the thumb on the left and body text on the right. That layout feels worse than the older stacked Reader (text above, image below) and is harder to scan.

## Solution

Always stack Timeline Media Posts: header → full-width body → reserved ~24×8 thumb → engagement. Keep `+N` and the stable loading reserve. Drop side-by-side, wrap-under, and the wide/narrow layout switch. Detail stays unchanged.

## Test seam

Reader UI model rendered `View` / post layout and height budgeting (same family as existing `layout_media`, `wrap`, `media_indent`, `viewport` tests).
