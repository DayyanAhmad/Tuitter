# 01 — Wide Timeline side-by-side card

**What to build:** On a wide terminal, a Media Post shows DisplayName/@handle full-width above; a compact fit/letterbox thumb (~24×8) on the left; short body text on the right; engagement under the full card. Text-only Posts stay stacked. While Media is loading or failed, the left column still reserves the full thumb box so layout height does not jump when the image arrives.

**Blocked by:** None — can start immediately.

**Status:** done

- [x] Wide Timeline Media Post renders header above a side-by-side thumb + body block
- [x] Thumb uses capped ~24×8 fit/letterbox (not Detail’s larger size)
- [x] Engagement sits under the full card, not under one column
- [x] Text-only Posts remain stacked (no empty left column)
- [x] Loading/failed Media reserves the thumb box height
- [x] Detail view layout and keys remain unchanged
