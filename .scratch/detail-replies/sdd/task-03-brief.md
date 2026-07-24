# Task 03 — Detail page scroll

**What to build:** In Detail, `j`/`k` and arrows scroll the whole page (original Post + replies). Focus for actions stays on the original Post; Like/`o`/`y` still target it; `n`/`p` still cycle Media; Esc returns to Timeline.

**Blocked by:** 01 (done)

## Acceptance

- [ ] `j`/`k` and arrows scroll Detail when content exceeds terminal height
- [ ] Like/`o`/`y` still act on original Post only
- [ ] `n`/`p` Media carousel still works
- [ ] Esc returns to Timeline
- [ ] Help/footer reflect scroll in Detail

TDD. Commit on main. Report → `.scratch/detail-replies/sdd/task-03-report.md`

Preserve Kitty placeholder integrity when scrolling (per-line FG already fixed for Timeline).
