# Centered Reader column (80-col cap)

Status: ready-for-agent

Glossary: `CONTEXT.md`  
Design decisions: grilled 2026-07-24 (confirmed)  
ADRs: `docs/adr/0007`, `0011`, `0012`, `0015` (Detail replies)

## Problem Statement

On a wide Ghostty pane the Reader stretches edge-to-edge. Posts and chrome feel sparse and hard to scan; there is no stable reading measure, and the UI does not read as a centered card strip with breathing room on both sides.

## Solution

Render the whole Reader (brand, errors, Timeline/Detail, help, footer) in one centered content column capped at **80** columns. When the terminal is wider than 80, leftover columns become equal left and right margins. When the terminal is 80 or narrower, use the full width (no side margins). Content stays left-aligned inside the column. Kitty Media placeholders share the column’s left margin so images do not sit in the gutter.

## Test seam

Reader UI model rendered `View` (chrome + page + footer) under set terminal widths — same family as existing `layout_media`, `viewport`, `wrap`, `media_indent` tests. Assert margins/column width, shared chrome axis, Media indent alignment, Detail reply relative indent, and recenter after `WindowSizeMsg`.

## User Stories

1. As a Reader, I want the Timeline content capped at a readable width, so that long lines are easier to scan on ultrawide terminals.
2. As a Reader, I want equal empty space on the left and right of the Reader, so that the UI feels centered rather than glued to one edge.
3. As a Reader, I want Post text left-aligned inside that column, so that scanning names and bodies stays familiar.
4. As a Reader, I want the brand (`tuitter`) and home/detail label inside the same column, so chrome and Posts share one visual axis.
5. As a Reader, I want load/like/URL error banners inside the same column, so errors do not break the centered strip.
6. As a Reader, I want the status footer inside the same column, so help keys and position do not span full-bleed under a floating column.
7. As a Reader, I want the `?` help overlay inside the same column, so help matches the rest of the Reader layout.
8. As a Reader, I want Detail view to use the same centered column as the Timeline, so switching modes does not jump the content axis.
9. As a Reader, I want Detail replies to keep their relative indent under the original Post inside the column, so thread structure stays clear.
10. As a Reader, when my terminal is 80 columns or narrower, I want the Reader to use the full width, so I do not lose usable space on small panes.
11. As a Reader, when my terminal is wider than 80 columns, I want margins to grow equally on both sides, so the column stays centered as I resize.
12. As a Reader, when I resize the pane, I want the column to recenter immediately, so layout does not stay wrong until I refresh.
13. As a Reader, I want Media thumbs indented with the column (not in the side gutter), so Kitty images line up with Post text.
14. As a Reader, I want Focus caret and the existing small Post body indent preserved inside the column, so Focus still reads clearly.
15. As a Reader, I want chrome (brand/footer) flush to the column edge while Posts keep their inner indent, so hierarchy stays clear.
16. As a Reader, I want stacked Timeline Media (text above image) to keep working inside the column, so recent Media layout work is not undone.
17. As a Reader, I want multi-image `+N` hints to remain visible on thumbs inside the column, so I still know there are extra photos.
18. As a Reader, I want loading/failed Media to still reserve the thumb box inside the column, so height does not jump when images arrive.
19. As a Reader, I want Timeline height packing/visible range to account for the column width, so scrolling neighbors still fill the pane correctly.
20. As a Reader, I want Detail scroll clamping to remain correct with the centered chrome/footer, so j/k scrolling does not clip oddly.
21. As a Reader, I want Like / open / copy / refresh keys to keep working unchanged, so layout polish does not break actions.
22. As a Reader, I want Session expiry and hard-stop behavior unchanged, so centering is purely presentational.
23. As a developer-agent, I want tests at the View seam for width 80, width &lt; 80, and width &gt; 80 (e.g. 120), so regressions in margins are caught.
24. As a developer-agent, I want a resize test via `WindowSizeMsg`, so recentering is locked.
25. As a developer-agent, I want Media indent tests to assert placeholder rows share the column left margin, so Kitty alignment cannot silently drift.
26. As a Reader on ~120 columns, I want roughly 10 empty columns on each side of an 80-col strip, so the “success look” from design is met.
27. As a Reader, I want text-only Posts and Media Posts to share the same column rules, so layout is consistent across Post kinds.
28. As a Reader, I want help closed/open states both to respect the column, so toggling `?` does not flash full-bleed chrome.

## Implementation Decisions

- Modify the Reader UI module that owns `View`, chrome, page content, footer pinning, Post rendering, Media placeholder indentation, and Detail replies section — not GraphQL/domain/Session layers.
- Introduce a single content-width / left-margin calculation derived from terminal width: `contentWidth = min(terminalWidth, 80)`; `leftMargin = (terminalWidth - contentWidth) / 2` (integer math; right margin absorbs any odd leftover or split evenly per existing Go/lipgloss norms in the codebase).
- All chrome and page strings that currently assume full terminal width must wrap/render against `contentWidth`, then be offset by `leftMargin` (or equivalent lipgloss placement) so the strip is centered.
- Brand/footer/help/error banners: flush to the column’s left edge (no extra 2-col pad beyond the column).
- Posts: keep existing Focus caret / ~2-col body indent **inside** the column.
- Detail replies: keep today’s relative thread indent, measured inside the column (not an extra outer margin beyond the column).
- Kitty Media: placeholder row indentation must include the column left margin so unicode placeholders align with the Post column; preserve existing per-row FG / ClearAll-on-resize policy.
- Recenter on every `WindowSizeMsg`; do not defer margin recompute to refresh-only.
- Ship Timeline and Detail together in this change (no mode-specific dual layout).
- No new user-facing settings/config for column width in this slice (fixed 80).
- Respect ADR 0007 (spacious Timeline), 0011 (Kitty placeholders), 0012 (Detail Media carousel), and Detail replies behavior already shipped.

## Testing Decisions

- Good tests assert observable `View` output and layout geometry (leading spaces / content column width / order), not private helper names.
- Test the Reader UI module at the confirmed seam: rendered `View` (+ `Update` with `WindowSizeMsg` for resize).
- Prior art: `layout_media_test.go`, `viewport_test.go`, `wrap_test.go`, `media_indent_test.go`, Detail scroll/replies tests in `detail_test.go`.
- Required coverage themes:
  - width ≤ 80 → no side margins (full-bleed column)
  - width &gt; 80 (e.g. 120) → centered 80-col strip with equal side margins (~10 each at 120)
  - brand, footer, and a Post body share the same left margin
  - help overlay shares the column
  - Media placeholder indent matches column left margin
  - Detail replies remain relatively indented inside the column
  - resize recenters
- Do not require screenshot/visual golden files; text geometry assertions are enough.

## Out of Scope

- Configurable column width or user preference UI
- Side-by-side Media layout (already rejected; stacked Media stays)
- Avatars, OSC 8 / hyperlink work beyond whatever already exists on other branches
- Video/GIF Media
- Changing Session auth, Like semantics, or GraphQL fetch
- Horizontal scrolling / hard minimum content floor below terminal width
- Replacing ADR 0007’s spacious density with denser packing

## Further Notes

- Builds on Timeline stacked Media (`text above image`); centering is an orthogonal chrome/measure change.
- Primary checkout may differ from the stacked-media worktree; implement against the branch that contains the stacked Timeline Media commits if both are required visually.
- Odd terminal widths: prefer equal margins with a 1-col remainder on one side rather than shrinking below 80 when terminal &gt; 80.
