# 04 — Narrow terminal stacked fallback

**What to build:** Below ~60 terminal columns, Media Posts fall back to stacked layout (image under text) so the body is not crushed into a tiny column. Crossing the width threshold switches between side-by-side and stacked without breaking Detail.

**Blocked by:** 01 — Wide Timeline side-by-side card

**Status:** done

- [x] Below ~60 cols, Media Posts render stacked (body then Media)
- [x] At/above the wide threshold, side-by-side from ticket 01 still applies
- [x] Resizing across the threshold updates layout on the next render
- [x] Detail remains stacked at all widths for this slice
