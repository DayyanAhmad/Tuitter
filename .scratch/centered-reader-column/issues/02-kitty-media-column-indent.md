# 02 — Kitty Media indent follows column margin

**What to build:** On the centered Reader column, Timeline and Detail Media placeholders indent with the column’s left margin so Kitty images line up with Post text and do not sit in the side gutter. Stacked Timeline Media, `+N`, and loading/failed thumb reserve continue to work inside the column.

**Blocked by:** 01 — Centered Reader column (chrome + Timeline + Detail)

**Status:** ready-for-agent

- [ ] Wide-terminal Timeline Media placeholder rows share the column left margin (not the terminal’s left edge alone)
- [ ] Detail Media placeholders also respect the column left margin
- [ ] Stacked text-above-thumb Timeline Media still renders correctly inside the column
- [ ] Multi-image `+N` and loading/failed thumb reserve still behave as today inside the column
