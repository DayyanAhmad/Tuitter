# Task 02 — Long text continues under the thumb

**What to build:** When a Media Post’s body is taller than the thumb, text wraps in the right column beside the thumb first, then continues full-width under the thumb. Timeline packing / height budgeting accounts for that so the visible page around Focus still fills the terminal correctly.

**Blocked by:** 01 — Wide Timeline side-by-side card (done)

**Status:** ready-for-agent

## Acceptance criteria

- [ ] Long body appears beside the thumb, then continues full-width underneath
- [ ] Body does not stay forever in a narrow right column only
- [ ] `visibleRange` / packing height includes wrap-under lines so neighbors still fill a tall terminal
- [ ] Engagement remains under the full card after the continued text

## Exact values

- Thumb height for wrap split: Timeline thumb rows (~8)
- Side-by-side only when wide Timeline Media Post (Task 01 path)
- Do not implement +N or narrow fallback

## Test seam (TDD required)

`internal/ui` View/postView tests — assert structure of long-body Media Post (text beside then under); assert packing still shows neighbors on a tall terminal when Focus has a long Media Post.

## Out of scope

- Multi-image +N (Task 03)
- Narrow stacked fallback (Task 04)
