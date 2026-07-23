# 05 — Like from Focus

**What to build:** From Focus, the user can Like or unlike a Post with optimistic UI; non-auth failures revert and stay in-app.

**Blocked by:** 04 — Live Timeline in Reader.

**Status:** done

- [x] Key toggles Like on the Focused Post against X via the client port
- [x] UI updates optimistically (count + liked state) and reverts on failure
- [x] Non-auth Like errors are visible without quitting the Reader
- [x] Client Like behavior is covered at the X client seam (HTTP double)
