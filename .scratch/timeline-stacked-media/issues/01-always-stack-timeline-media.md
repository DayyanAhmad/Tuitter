# 01 — Always-stack Timeline Media

**What to build:** At every Timeline width, a Media Post shows DisplayName/@handle, then full-width body text, then a compact fit/letterbox thumb (~24×8) under the text, then engagement under the full card. Wide terminals no longer put the thumb beside the body; wrap-under and the wide/narrow layout switch for stacking vs side-by-side are gone. Text-only Posts stay stacked. Detail layout and keys stay unchanged. Height packing matches the stacked card so neighbors still fill the terminal.

**Blocked by:** None — can start immediately.

**Status:** done

- [x] Wide Timeline Media Posts render body above the thumb (not side-by-side)
- [x] Narrow Timeline Media Posts remain stacked the same way
- [x] Engagement sits under the full card
- [x] Text-only Posts remain stacked (no empty media column)
- [x] Visible-range / packing height matches the stacked card (no beside/under split)
- [x] Detail view layout and keys remain unchanged
