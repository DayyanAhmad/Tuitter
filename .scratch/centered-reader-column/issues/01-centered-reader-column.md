# 01 — Centered Reader column (chrome + Timeline + Detail)

**What to build:** The whole Reader (brand, errors, Timeline and Detail page content, help overlay, footer) renders in one centered content column capped at 80 columns. When the terminal is wider than 80, leftover space becomes equal left/right margins; at 80 or narrower, use full width with no side margins. Content is left-aligned inside the column. Chrome is flush to the column edge; Posts keep the existing small inner indent / Focus caret; Detail replies keep their relative indent under the original Post. Resizing the terminal recenters immediately.

**Blocked by:** None — can start immediately.

**Status:** ready-for-agent

- [ ] Terminal width > 80 yields a centered ~80-col strip with equal side margins
- [ ] Terminal width ≤ 80 is full-bleed (no side margins)
- [ ] Brand, errors, Timeline/Detail content, help, and footer share the same column left edge
- [ ] Posts keep inner indent / Focus caret inside the column; chrome stays flush to the column edge
- [ ] Detail replies keep relative indent inside the column
- [ ] `WindowSizeMsg` recenters the column without requiring a Timeline refresh
