# 02 — Long text continues under the thumb

**What to build:** When a Media Post’s body is taller than the thumb, text wraps in the right column beside the thumb first, then continues full-width under the thumb. Timeline packing / height budgeting accounts for that so the visible page around Focus still fills the terminal correctly.

**Blocked by:** 01 — Wide Timeline side-by-side card

**Status:** done

- [x] Long body appears beside the thumb, then continues full-width underneath
- [x] Body does not stay forever in a narrow right column only
- [x] `visibleRange` / packing height includes wrap-under lines so neighbors still fill a tall terminal
- [x] Engagement remains under the full card after the continued text
