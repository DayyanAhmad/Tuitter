# 05 — Like from Focus

**What to build:** From Focus, the user can Like or unlike a Post with optimistic UI; non-auth failures revert and stay in-app.

**Blocked by:** 04 — Live Timeline in Reader.

**Status:** ready-for-agent

- [ ] Key toggles Like on the Focused Post against X via the client port
- [ ] UI updates optimistically (count + liked state) and reverts on failure
- [ ] Non-auth Like errors are visible without quitting the Reader
- [ ] Client Like behavior is covered at the X client seam (HTTP double)
