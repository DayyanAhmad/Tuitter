# Task 04 — Load more with `m`

**What to build:** When more replies exist, Detail shows a footer/hint; `m` loads next page and appends. No cursor → clean stop. Help lists `m`.

**Blocked by:** 01 (done)

## Acceptance

- [ ] Hint/footer when next cursor exists
- [ ] `m` appends next page in API order
- [ ] No cursor → `m` does not spin forever
- [ ] Help documents `m`
- [ ] Tests cover pagination + end-of-list

Use NextCursor from Task 01 xclient if present; extend if needed.
TDD. Commit on main. Report → `.scratch/detail-replies/sdd/task-04-report.md`
